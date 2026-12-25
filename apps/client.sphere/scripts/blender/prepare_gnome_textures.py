#!/usr/bin/env python3
"""Export the gnome GLB with grayscale L2 textures from the local store.

Extracts the selected MDwarf_m000 textures from the L2 local store with
umodel, converts them to opaque grayscale with a shared contrast range,
assigns one material/image per mesh and exports the GLB with the idle/run/cast
animation clips.

Usage:
    blender --background --python scripts/blender/prepare_gnome_textures.py -- \
        --blend ~/Projects/iwwwanow_garden_local/out/blend/dwarf.m.m000.blend \
        --out assets/models/gnome.glb \
        --idle Wait_Hand_MDwarf --run Run_Hand_MDwarf --cast CastShort_MDwarf
"""

from __future__ import annotations

import argparse
import os
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

import bpy
import numpy as np
from PIL import Image

# Source texture per mesh part (suffix -> L2 texture object in mdwarf.utx).
TEXTURE_BY_PART = {
    'b': 'MDwarf_m000_t1000_b',
    'f': 'MDwarf_m000_t00_f',
    'g': 'MDwarf_m000_t1000_g',
    'l': 'MDwarf_m000_t1000_l',
    'u': 'MDwarf_m000_t1000_u',
    'bh': 'MDwarf_m000_t00_m00_bh',
}
# Shared grayscale tone range (uiu GRAY-44..GRAY-72/94 style, kept soft).
TONE_LOW = 40.0
TONE_HIGH = 175.0
PERCENTILE_LOW = 2.0
PERCENTILE_HIGH = 98.0


def parse_args() -> argparse.Namespace:
    argv = sys.argv[sys.argv.index('--') + 1:] if '--' in sys.argv else []
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--blend', required=True, type=Path, help='Source .blend file')
    parser.add_argument('--out', required=True, type=Path, help='Output .glb file')
    parser.add_argument('--idle', required=True, help='Source action name for idle')
    parser.add_argument('--run', required=True, help='Source action name for run')
    parser.add_argument('--cast', help='Optional source action name for cast')
    parser.add_argument(
        '--interlude',
        type=Path,
        default=Path.home() / 'Projects/iwwwanow_garden_local/interlude',
        help='Path to the L2 interlude directory (default: %(default)s)',
    )
    parser.add_argument(
        '--work-dir',
        type=Path,
        default=None,
        help='Temporary extraction directory (default: /tmp/opencode/gnome-textures-XXXX)',
    )
    return parser.parse_args(argv)


def mesh_part(name: str) -> str | None:
    if name == 'MDwarf_m000_b':
        return 'b'
    if name == 'MDwarf_m000_f':
        return 'f'
    if name == 'MDwarf_m000_g':
        return 'g'
    if name == 'MDwarf_m000_l':
        return 'l'
    if name == 'MDwarf_m000_u' or name.startswith('MDwarf_m000_u.'):
        return 'u'
    if name == 'MDwarf_m000_m00_bh':
        return 'bh'
    return None


def extract_texture(interlude: Path, work_dir: Path, texture_name: str) -> Path:
    utx_rel = 'systextures/mdwarf.utx'
    result = subprocess.run(
        [
            'umodel', '-game=l2', f'-path={interlude}', '-export', '-png',
            f'-out={work_dir}', f'-obj={texture_name}', utx_rel,
        ],
        capture_output=True,
        text=True,
    )
    if result.returncode != 0:
        raise SystemExit(f'umodel failed for {texture_name}:\n{result.stderr[-2000:]}')
    path = work_dir / 'mdwarf' / 'Texture' / f'{texture_name}.png'
    if not path.is_file():
        raise SystemExit(f'texture not found after umodel export: {path}')
    return path


def convert_texture(source: Path, destination: Path) -> tuple[float, float, float]:
    with Image.open(source) as image:
        rgba = np.asarray(image.convert('RGBA')).astype(np.float32)
    rgb = rgba[:, :, :3]
    alpha = rgba[:, :, 3]
    valid = alpha > 0
    luminance = 0.2126 * rgb[:, :, 0] + 0.7152 * rgb[:, :, 1] + 0.0722 * rgb[:, :, 2]

    if valid.any():
        values = luminance[valid]
        low = float(np.percentile(values, PERCENTILE_LOW))
        high = float(np.percentile(values, PERCENTILE_HIGH))
    else:
        low = 0.0
        high = 255.0
    if high - low < 1.0:
        high = low + 1.0

    normalized = np.clip((luminance - low) / (high - low), 0.0, 1.0)
    mapped = normalized * (TONE_HIGH - TONE_LOW) + TONE_LOW
    if valid.any():
        fill = float(mapped[valid].mean())
        mapped = np.where(valid, mapped, fill)
    else:
        mapped = np.full_like(mapped, (TONE_LOW + TONE_HIGH) * 0.5)
    gray = np.clip(np.rint(mapped), 0, 255).astype(np.uint8)
    image = Image.fromarray(gray, mode='L').convert('RGB')
    destination.parent.mkdir(parents=True, exist_ok=True)
    image.save(destination, format='PNG', optimize=True)
    values = gray[valid] if valid.any() else gray
    return float(values.mean()), float(np.percentile(values, 5)), float(np.percentile(values, 95))


def main() -> None:
    args = parse_args()
    interlude = args.interlude.expanduser().resolve()
    if not interlude.is_dir():
        raise SystemExit(f'Interlude directory not found: {interlude}')
    remove_work_dir = False
    if not args.work_dir:
        base = Path('/tmp/opencode') if Path('/tmp/opencode').is_dir() else None
        work_dir = Path(tempfile.mkdtemp(prefix='gnome-textures-', dir=base))
        remove_work_dir = True
    else:
        work_dir = args.work_dir.resolve()
        work_dir.mkdir(parents=True, exist_ok=True)
    try:
        export_gnome(args, interlude, work_dir)
    finally:
        if remove_work_dir:
            shutil.rmtree(work_dir, ignore_errors=True)


def export_gnome(args: argparse.Namespace, interlude: Path, work_dir: Path) -> None:

    selected = {'idle': args.idle, 'run': args.run}
    if args.cast:
        selected['cast'] = args.cast
    if len(set(selected.values())) != len(selected):
        raise SystemExit('idle, run and cast actions must be different')

    bpy.ops.wm.open_mainfile(filepath=str(args.blend))

    actions = bpy.data.actions
    for name in selected.values():
        if name not in actions:
            raise SystemExit(f'Action not found: {name}')
    chosen = [actions[name] for name in selected.values()]
    for action in list(actions):
        if action not in chosen:
            actions.remove(action)
    for stable_name, source_name in selected.items():
        actions[source_name].name = stable_name
    idle = actions['idle']

    armatures = [obj for obj in bpy.context.scene.objects if obj.type == 'ARMATURE']
    if not armatures:
        raise SystemExit('No armature in scene')
    armature = armatures[0]
    if armature.animation_data is None:
        armature.animation_data_create()
    armature.animation_data.action = idle
    if hasattr(armature.animation_data, 'action_slot') and idle.slots:
        armature.animation_data.action_slot = idle.slots[0]

    processed: dict[str, Path] = {}
    used_parts: set[str] = set()
    for obj in bpy.context.scene.objects:
        if obj.type != 'MESH':
            continue
        part = mesh_part(obj.name)
        if part is None:
            raise SystemExit(f'Unknown gnome mesh: {obj.name}')
        if not obj.data.uv_layers:
            raise SystemExit(f'Mesh has no UV map: {obj.name}')
        used_parts.add(part)
        texture_name = TEXTURE_BY_PART[part]
        if texture_name not in processed:
            extracted = extract_texture(interlude, work_dir, texture_name)
            destination = work_dir / 'processed' / f'{texture_name}.png'
            mean, p5, p95 = convert_texture(extracted, destination)
            print(f'TEXTURE {texture_name}: mean={mean:.1f} p5={p5:.0f} p95={p95:.0f}')
            processed[texture_name] = destination

        material = bpy.data.materials.new(name=f'gnome_{part}')
        material.use_nodes = True
        material.use_backface_culling = False
        nodes = material.node_tree.nodes
        links = material.node_tree.links
        nodes.clear()
        output = nodes.new('ShaderNodeOutputMaterial')
        bsdf = nodes.new('ShaderNodeBsdfPrincipled')
        bsdf.inputs['Base Color'].default_value = (1.0, 1.0, 1.0, 1.0)
        bsdf.inputs['Metallic'].default_value = 0.0
        bsdf.inputs['Roughness'].default_value = 0.5
        texture = nodes.new('ShaderNodeTexImage')
        texture.image = bpy.data.images.load(str(processed[texture_name]))
        links.new(texture.outputs['Color'], bsdf.inputs['Base Color'])
        links.new(bsdf.outputs['BSDF'], output.inputs['Surface'])

        obj.data.materials.clear()
        obj.data.materials.append(material)
        for polygon in obj.data.polygons:
            polygon.material_index = 0

    if used_parts != set(TEXTURE_BY_PART):
        raise SystemExit(f'Not all gnome parts found: used={sorted(used_parts)}')

    args.out.parent.mkdir(parents=True, exist_ok=True)
    result = bpy.ops.export_scene.gltf(
        filepath=str(args.out),
        export_format='GLB',
        export_animations=True,
        export_animation_mode='ACTIONS',
        export_force_sampling=True,
        export_optimize_animation_size=False,
        export_skins=True,
        export_morph=True,
        export_yup=True,
        export_apply=False,
        export_materials='EXPORT',
        export_texcoords=True,
        export_normals=True,
        export_image_format='AUTO',
    )
    if 'FINISHED' not in result:
        raise SystemExit(f'glTF export failed: {result}')
    print(f'EXPORTED {args.out} ({args.out.stat().st_size} bytes)')


if __name__ == '__main__':
    main()

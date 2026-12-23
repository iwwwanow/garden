#!/usr/bin/env python3
"""Build click_marker.blend from L2 click-effect textures in the local store.

Ground part: flat layers with textures fx_m_t0152 (glow ring) and fx_m_t0153
(orb). Vertical part: billboard quad with texture fx_m_t0154 (pointer).
All textures come from LineageEffectsTextures.utx, are converted to the
approved gray palette (RGB 83,83,83, alpha from luminance) and packed into one
atlas so the exported model uses a single material/texture.

Usage:
    blender --background --python scripts/blender/prepare_click_marker_blend.py -- \
        --interlude ~/Projects/iwwwanow_garden_local/interlude \
        --out ~/Projects/iwwwanow_garden_local/out/blend/click_marker.blend
"""

from __future__ import annotations

import argparse
import subprocess
import sys
import tempfile
from pathlib import Path

import bpy
from PIL import Image

PALETTE_GRAY = (83, 83, 83)  # uiu GRAY-44
TEXTURES = ("fx_m_t0152", "fx_m_t0153", "fx_m_t0154")
ATLAS_SIZE = 512
# UV-origin (u0, v0) of a 256x256 cell inside the 512x512 atlas.
ATLAS_CELLS = {
    "fx_m_t0152": (0.0, 0.5),
    "fx_m_t0153": (0.5, 0.5),
    "fx_m_t0154": (0.0, 0.0),
}
# (object name, texture, size, z-offset in Blender Z-up)
GROUND_LAYERS = [
    ("marker_ring", "fx_m_t0152", 1.15, 0.005),
    ("marker_orb", "fx_m_t0153", 0.75, 0.010),
]


def parse_args() -> argparse.Namespace:
    argv = sys.argv[sys.argv.index('--') + 1:] if '--' in sys.argv else []
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        '--interlude',
        type=Path,
        default=Path.home() / 'Projects/iwwwanow_garden_local/interlude',
    )
    parser.add_argument(
        '--out',
        type=Path,
        default=Path.home() / 'Projects/iwwwanow_garden_local/out/blend/click_marker.blend',
    )
    parser.add_argument(
        '--textures-dir',
        type=Path,
        default=Path.home() / 'Projects/iwwwanow_garden_local/out/click_marker',
    )
    return parser.parse_args(argv)


def extract_texture(interlude: Path, work: Path, name: str) -> Path:
    result = subprocess.run(
        ['umodel', '-game=l2', f'-path={interlude}', '-export', '-png', f'-out={work}',
         f'-obj={name}', 'systextures/LineageEffectsTextures.utx'],
        capture_output=True,
        text=True,
    )
    if result.returncode != 0:
        raise SystemExit(f'umodel failed for {name}:\n{result.stderr[-2000:]}')
    src = work / 'LineageEffectsTextures' / 'Texture' / f'{name}.png'
    if not src.is_file():
        raise SystemExit(f'Texture not found after umodel export: {src}')
    dst = work / f'{name}_marker.png'
    with Image.open(src) as image:
        alpha = image.convert('L')
        rgba = Image.new('RGBA', image.size, (*PALETTE_GRAY, 255))
        rgba.putalpha(alpha)
        rgba.save(dst)
    return dst


def build_atlas(paths: dict[str, Path], dst: Path) -> Path:
    atlas = Image.new('RGBA', (ATLAS_SIZE, ATLAS_SIZE), (*PALETTE_GRAY, 0))
    placements = {
        "fx_m_t0152": (0, 0),
        "fx_m_t0153": (256, 0),
        "fx_m_t0154": (0, 256),
    }
    for name, (x, y) in placements.items():
        with Image.open(paths[name]) as cell:
            atlas.paste(cell, (x, y))
    atlas.save(dst)
    return dst


def make_material(image_path: Path) -> bpy.types.Material:
    image = bpy.data.images.load(str(image_path))
    image.pack()
    material = bpy.data.materials.new('click_marker_material')
    material.use_nodes = True
    nodes = material.node_tree.nodes
    links = material.node_tree.links
    bsdf = nodes.get('Principled BSDF')
    texture = nodes.new('ShaderNodeTexImage')
    texture.image = image
    links.new(texture.outputs['Color'], bsdf.inputs['Base Color'])
    links.new(texture.outputs['Alpha'], bsdf.inputs['Alpha'])
    if hasattr(material, 'surface_render_method'):
        material.surface_render_method = 'BLENDED'
    if hasattr(material, 'blend_method'):
        material.blend_method = 'BLEND'
    return material


def create_quad(name: str, material: bpy.types.Material, cell: tuple[float, float],
                vertices: list[tuple[float, float, float]]) -> None:
    mesh = bpy.data.meshes.new(name)
    mesh.from_pydata(vertices, [], [(0, 1, 2, 3)])
    mesh.uv_layers.new(name='UVMap')
    uv = mesh.uv_layers.active.data
    u0, v0 = cell
    coords = [(0, 0), (1, 0), (1, 1), (0, 1)]
    for loop, (u, v) in zip(uv, coords):
        loop.uv = (u0 + 0.5 * u, v0 + 0.5 * v)
    obj = bpy.data.objects.new(name, mesh)
    bpy.context.scene.collection.objects.link(obj)
    mesh.materials.append(material)


def create_ground_quad(name: str, material: bpy.types.Material, cell: tuple[float, float],
                       size: float, z: float) -> None:
    h = size / 2.0
    create_quad(name, material, cell, [(-h, -h, z), (h, -h, z), (h, h, z), (-h, h, z)])


def main() -> None:
    args = parse_args()
    bpy.ops.wm.read_factory_settings(use_empty=True)
    args.textures_dir.mkdir(parents=True, exist_ok=True)

    with tempfile.TemporaryDirectory(prefix='click-marker-') as tmp_name:
        tmp = Path(tmp_name)
        palette_paths = {}
        for name in TEXTURES:
            png = extract_texture(args.interlude, tmp, name)
            saved = args.textures_dir / png.name
            saved.write_bytes(png.read_bytes())
            palette_paths[name] = saved
        atlas_path = build_atlas(palette_paths, args.textures_dir / 'click_marker_atlas.png')

    material = make_material(atlas_path)
    for obj_name, tex_name, size, z in GROUND_LAYERS:
        create_ground_quad(obj_name, material, ATLAS_CELLS[tex_name], size, z)

    # Vertical pointer: plane in XZ, facing +Y, bottom at z=0.15, top at z=1.75.
    create_quad(
        'marker_pointer', material, ATLAS_CELLS["fx_m_t0154"],
        [(-0.8, 0.0, 0.15), (0.8, 0.0, 0.15), (0.8, 0.0, 1.75), (-0.8, 0.0, 1.75)],
    )

    args.out.parent.mkdir(parents=True, exist_ok=True)
    bpy.ops.wm.save_as_mainfile(filepath=str(args.out), compress=True)
    print(f'SAVED {args.out}')


if __name__ == '__main__':
    main()

#!/usr/bin/env python3
"""Export a character .blend to .glb with two or three renamed animation clips.

The source .blend contains many actions (all L2 animations). This script keeps
only the selected idle/run actions (and optional cast action), renames them to
stable names and exports a binary glTF. It never saves the source .blend.

With --flat-palette the meshes are painted with a fixed directional light baked
into per-face vertex colors from the uiu gray palette: no textures, no smooth
shading, no subdivision surface; the light is fixed in model space.

Usage:
    blender --background --python scripts/blender/export_character_glb.py -- \
        --blend /path/to/character.blend \
        --out assets/models/character.glb \
        --idle Wait_Hand_MDwarf --run Run_Hand_MDwarf \
        [--cast CastShort_MDwarf] [--flat-palette]
"""

from __future__ import annotations

import argparse
import sys
from pathlib import Path

import bpy
from mathutils import Vector

# uiu gray palette steps used for the flat faceted shading (GRAY-44..GRAY-94).
# Six scene tones shared with the surrounding objects; the darkest step stays
# reserved for faces turned away from the light.
# Values are stored as palette sRGB bytes in the linear COLOR_0 channel: raylib
# multiplies raw vertex colors in its default shader without an sRGB conversion,
# so writing the palette byte as the linear value displays the exact palette tone.
FLAT_PALETTE = (
    ('GRAY-44', 83),
    ('GRAY-58', 122),
    ('GRAY-72', 164),
    ('GRAY-85', 206),
    ('GRAY-91', 224),
    ('GRAY-94', 235),
)
# Fixed light direction in Blender model space (upper front-left light).
FLAT_LIGHT_DIRECTION = Vector((-0.35, -0.55, 0.75)).normalized()
FLAT_TONE_THRESHOLDS = (0.16, 0.32, 0.48, 0.64, 0.80)


def parse_args() -> argparse.Namespace:
    argv = sys.argv[sys.argv.index('--') + 1:] if '--' in sys.argv else []
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--blend', required=True, type=Path, help='Source .blend file')
    parser.add_argument('--out', required=True, type=Path, help='Output .glb file')
    parser.add_argument('--idle', required=True, help='Source action name for idle')
    parser.add_argument('--run', required=True, help='Source action name for run')
    parser.add_argument('--cast', help='Optional source action name for cast')
    parser.add_argument(
        '--flat-palette',
        action='store_true',
        help='Bake fixed directional light into per-face uiu gray vertex colors '
             '(no textures, flat faces, no subdivision surface)',
    )
    return parser.parse_args(argv)


def flat_tone(face_normal: Vector) -> int:
    t = (face_normal.dot(FLAT_LIGHT_DIRECTION) + 1.0) * 0.5
    index = sum(t >= threshold for threshold in FLAT_TONE_THRESHOLDS)
    return FLAT_PALETTE[index][1]


def apply_flat_palette() -> None:
    for obj in bpy.context.scene.objects:
        if obj.type != 'MESH':
            continue
        mesh = obj.data
        for modifier in list(obj.modifiers):
            if modifier.type == 'SUBSURF':
                obj.modifiers.remove(modifier)
        for polygon in mesh.polygons:
            polygon.use_smooth = False
        material = bpy.data.materials.get('flat_palette')
        if material is None:
            material = bpy.data.materials.new(name='flat_palette')
            material.use_nodes = True
            material.use_backface_culling = False
            bsdf = material.node_tree.nodes.get('Principled BSDF')
            bsdf.inputs['Base Color'].default_value = (1.0, 1.0, 1.0, 1.0)
            bsdf.inputs['Metallic'].default_value = 0.0
            bsdf.inputs['Roughness'].default_value = 0.5
        mesh.materials.clear()
        mesh.materials.append(material)
        for polygon in mesh.polygons:
            polygon.material_index = 0
        existing = mesh.color_attributes.get('Col')
        if existing is not None:
            mesh.color_attributes.remove(existing)
        colors = mesh.color_attributes.new(name='Col', type='FLOAT_COLOR', domain='CORNER')
        mesh.color_attributes.active_color = colors
        for polygon in mesh.polygons:
            tone = flat_tone(polygon.normal) / 255.0
            for loop_index in polygon.loop_indices:
                colors.data[loop_index].color = (tone, tone, tone, 1.0)


def main() -> None:
    args = parse_args()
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

    # Keep only the selected clips so the exporter (ACTIONS mode) writes
    # exactly those animations named after their stable names.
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

    if args.flat_palette:
        apply_flat_palette()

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
        export_texcoords=not args.flat_palette,
        export_vertex_color='ACTIVE' if args.flat_palette else 'MATERIAL',
        export_active_vertex_color_when_no_material=args.flat_palette,
    )
    if 'FINISHED' not in result:
        raise SystemExit(f'glTF export failed: {result}')
    print(f'EXPORTED {args.out} ({args.out.stat().st_size} bytes)')


if __name__ == '__main__':
    main()

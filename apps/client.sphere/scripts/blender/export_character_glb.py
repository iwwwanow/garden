#!/usr/bin/env python3
"""Export a character .blend to .glb with two or three renamed animation clips.

The source .blend contains many actions (all L2 animations). This script keeps
only the selected idle/run actions (and optional cast action), renames them to
stable names and exports a binary glTF with embedded textures. It never saves
the source .blend.

Usage:
    blender --background --python scripts/blender/export_character_glb.py -- \
        --blend /path/to/character.blend \
        --out assets/models/character.glb \
        --idle Wait_Hand_MDwarf --run Run_Hand_MDwarf \
        [--cast CastShort_MDwarf]
"""

from __future__ import annotations

import argparse
import sys
from pathlib import Path

import bpy


def parse_args() -> argparse.Namespace:
    argv = sys.argv[sys.argv.index('--') + 1:] if '--' in sys.argv else []
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--blend', required=True, type=Path, help='Source .blend file')
    parser.add_argument('--out', required=True, type=Path, help='Output .glb file')
    parser.add_argument('--idle', required=True, help='Source action name for idle')
    parser.add_argument('--run', required=True, help='Source action name for run')
    parser.add_argument('--cast', help='Optional source action name for cast')
    return parser.parse_args(argv)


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
    )
    if 'FINISHED' not in result:
        raise SystemExit(f'glTF export failed: {result}')
    print(f'EXPORTED {args.out} ({args.out.stat().st_size} bytes)')


if __name__ == '__main__':
    main()

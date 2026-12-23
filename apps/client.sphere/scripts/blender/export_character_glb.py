#!/usr/bin/env python3
"""Export a character .blend to .glb with exactly two renamed animation clips.

The source .blend contains many actions (all L2 animations). This script keeps
only the selected idle/run actions, renames them to stable names and exports a
binary glTF with embedded textures. It never saves the source .blend.

Usage:
    blender --background --python scripts/blender/export_character_glb.py -- \
        --blend /path/to/character.blend \
        --out assets/models/character.glb \
        --idle Wait_Hand_MDwarf --run Run_Hand_MDwarf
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
    return parser.parse_args(argv)


def main() -> None:
    args = parse_args()
    if args.idle == args.run:
        raise SystemExit('idle and run actions must be different')

    bpy.ops.wm.open_mainfile(filepath=str(args.blend))

    actions = bpy.data.actions
    for name in (args.idle, args.run):
        if name not in actions:
            raise SystemExit(f'Action not found: {name}')

    idle = actions[args.idle]
    run = actions[args.run]

    # Keep only the two clips so the exporter (ACTIONS mode) writes exactly
    # two animations named after their actions.
    for action in list(actions):
        if action not in (idle, run):
            actions.remove(action)

    idle.name = 'idle'
    run.name = 'run'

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

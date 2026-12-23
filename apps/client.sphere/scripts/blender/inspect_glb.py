#!/usr/bin/env python3
"""Import a .glb into an empty Blender scene and print its structure.

Usage:
    blender --background --python scripts/blender/inspect_glb.py -- \
        --glb assets/models/character.glb
"""

from __future__ import annotations

import argparse
import sys

import bpy
from mathutils import Vector


def parse_args() -> argparse.Namespace:
    argv = sys.argv[sys.argv.index('--') + 1:] if '--' in sys.argv else []
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--glb', required=True, help='Model .glb file')
    return parser.parse_args(argv)


def main() -> None:
    args = parse_args()
    bpy.ops.wm.read_factory_settings(use_empty=True)
    result = bpy.ops.import_scene.gltf(filepath=args.glb)
    if 'FINISHED' not in result:
        raise SystemExit(f'glTF import failed: {result}')

    meshes = [obj for obj in bpy.context.scene.objects if obj.type == 'MESH']
    armatures = [obj for obj in bpy.context.scene.objects if obj.type == 'ARMATURE']
    print(f'MESHES {len(meshes)}')
    for obj in meshes:
        print(f'  {obj.name} verts={len(obj.data.vertices)} polys={len(obj.data.polygons)}')
    print(f'ARMATURES {len(armatures)} bones={sum(len(a.data.bones) for a in armatures)}')
    print(f'ACTIONS {len(bpy.data.actions)}')
    for action in bpy.data.actions:
        start, end = action.frame_range
        print(f'  {action.name}\t{start:.2f}-{end:.2f}')
    print(f'IMAGES {len(bpy.data.images)}')

    points = [obj.matrix_world @ Vector(corner) for obj in meshes for corner in obj.bound_box]
    if points:
        lo = Vector((min(p.x for p in points), min(p.y for p in points), min(p.z for p in points)))
        hi = Vector((max(p.x for p in points), max(p.y for p in points), max(p.z for p in points)))
        print(f'BOUNDS min=({lo.x:.3f}, {lo.y:.3f}, {lo.z:.3f}) '
              f'max=({hi.x:.3f}, {hi.y:.3f}, {hi.z:.3f})')


if __name__ == '__main__':
    main()

#!/usr/bin/env python3
"""Export click_marker.blend to a GLB with embedded textures.

Usage:
    blender --background --python scripts/blender/export_click_marker_glb.py -- \
        --blend ~/Projects/iwwwanow_garden_local/out/blend/click_marker.blend \
        --out apps/client.sphere/assets/models/click_marker.glb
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
    return parser.parse_args(argv)


def main() -> None:
    args = parse_args()
    bpy.ops.wm.open_mainfile(filepath=str(args.blend))
    args.out.parent.mkdir(parents=True, exist_ok=True)
    result = bpy.ops.export_scene.gltf(
        filepath=str(args.out),
        export_format='GLB',
        export_animations=False,
        export_apply=False,
        export_yup=True,
    )
    if 'FINISHED' not in result:
        raise SystemExit(f'glTF export failed: {result}')
    print(f'EXPORTED {args.out} ({args.out.stat().st_size} bytes)')


if __name__ == '__main__':
    main()

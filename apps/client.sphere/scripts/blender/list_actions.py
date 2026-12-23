#!/usr/bin/env python3
"""List actions stored in a .blend file with their frame ranges.

Usage:
    blender --background --python scripts/blender/list_actions.py -- \
        --blend /path/to/character.blend
"""

from __future__ import annotations

import argparse
import sys

import bpy


def parse_args() -> argparse.Namespace:
    argv = sys.argv[sys.argv.index('--') + 1:] if '--' in sys.argv else []
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--blend', required=True, help='Source .blend file')
    return parser.parse_args(argv)


def main() -> None:
    args = parse_args()
    bpy.ops.wm.open_mainfile(filepath=args.blend)
    print(f'ACTIONS {len(bpy.data.actions)}')
    for action in bpy.data.actions:
        start, end = action.frame_range
        print(f'  {action.name}\t{start:.2f}-{end:.2f}')


if __name__ == '__main__':
    main()

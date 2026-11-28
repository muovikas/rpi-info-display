"""Prints the size of a STEP model and of its biggest solids.

Usage: .venv/Scripts/python tools/inspect_step.py models/10_1DP-CAPLCD.stp
"""
import sys

import cadquery as cq

shape = cq.importers.importStep(sys.argv[1])
bb = shape.val().BoundingBox()
print(f"whole model: x {bb.xmin:.1f}..{bb.xmax:.1f}  y {bb.ymin:.1f}..{bb.ymax:.1f}  z {bb.zmin:.1f}..{bb.zmax:.1f}")
print(f"size: {bb.xlen:.1f} x {bb.ylen:.1f} x {bb.zlen:.1f} mm")

solids = shape.solids().vals()
print(f"{len(solids)} solids; the 40 biggest:")
for s in sorted(solids, key=lambda s: -s.Volume())[:40]:
    b = s.BoundingBox()
    print(f"  vol {s.Volume():10.0f}  x {b.xmin:7.1f}..{b.xmax:7.1f}  y {b.ymin:7.1f}..{b.ymax:7.1f}  z {b.zmin:6.1f}..{b.zmax:6.1f}")

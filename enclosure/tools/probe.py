"""Measures how deep the panel is at given (x, y) points: the z range of
the model inside a 1 x 1 mm column there.

Usage: .venv/Scripts/python tools/probe.py model.stp x,y [x,y ...]
"""
import sys

import cadquery as cq

shape = cq.importers.importStep(sys.argv[1]).val()
for arg in sys.argv[2:]:
    x, y = (float(v) for v in arg.split(","))
    column = cq.Solid.makeBox(1, 1, 100, cq.Vector(x - 0.5, y - 0.5, -50))
    cut = shape.intersect(column)
    if not cut.Solids():
        print(f"x {x:6.1f} y {y:6.1f}: nothing")
        continue
    zs = sorted((s.BoundingBox().zmin, s.BoundingBox().zmax) for s in cut.Solids())
    print(f"x {x:6.1f} y {y:6.1f}: " + "  ".join(f"{a:.1f}..{b:.1f}" for a, b in zs))

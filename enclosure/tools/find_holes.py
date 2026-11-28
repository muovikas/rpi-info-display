"""Lists round holes and pins (cylindrical faces) in a STEP model.

Usage: .venv/Scripts/python tools/find_holes.py models/10_1DP-CAPLCD.stp [min_r] [max_r]
"""
import sys
from collections import defaultdict

import cadquery as cq

path = sys.argv[1]
min_r = float(sys.argv[2]) if len(sys.argv) > 2 else 0.8
max_r = float(sys.argv[3]) if len(sys.argv) > 3 else 3.0

shape = cq.importers.importStep(path)
found = defaultdict(list)
for i, solid in enumerate(shape.solids().vals()):
    for face in solid.Faces():
        if face.geomType() != "CYLINDER":
            continue
        r = face._geomAdaptor().Cylinder().Radius()
        if not (min_r <= r <= max_r):
            continue
        axis = face._geomAdaptor().Cylinder().Axis().Direction()
        if abs(axis.Z()) < 0.99:  # only holes along the z axis (through the panel)
            continue
        b = face.BoundingBox()
        cx, cy = (b.xmin + b.xmax) / 2, (b.ymin + b.ymax) / 2
        key = (round(cx, 1), round(cy, 1), round(r, 2))
        found[key].append((i, round(b.zmin, 1), round(b.zmax, 1)))

for (cx, cy, r), hits in sorted(found.items(), key=lambda kv: (kv[0][2], kv[0][0], kv[0][1])):
    zs = sorted({z for _, a, b in hits for z in (a, b)})
    solids = sorted({i for i, _, _ in hits})
    print(f"r {r:4.2f} (d {2*r:4.2f})  center x {cx:7.1f} y {cy:7.1f}  z {zs[0]}..{zs[-1]}  solids {solids}")

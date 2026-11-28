"""Checks that the printed parts are sound solids: valid, one piece, and
flat where they should be (no twist). Run from the enclosure folder.
"""
import os
import sys
from collections import Counter

sys.path.insert(0, os.getcwd())
import enclosure

for name, wp in (("frame", enclosure.make_frame()), ("back", enclosure.make_back())):
    shape = wp.val()
    solids = shape.Solids()
    print(f"{name}: valid={shape.isValid()}  solids={len(solids)}  volume={shape.Volume():.0f} mm³")
    # Every flat face should be parallel to a main plane; a twisted part
    # would have tilted faces.
    tilted = []
    for f in shape.Faces():
        if f.geomType() == "PLANE":
            n = f.normalAt()
            if max(abs(n.x), abs(n.y), abs(n.z)) < 0.999 and abs(abs(n.z) - 0.7071) > 0.01:
                tilted.append((round(n.x, 3), round(n.y, 3), round(n.z, 3)))
    print(f"  planar faces not along x/y/z (excluding 45° chamfers): {len(tilted)} {tilted[:5]}")
    zs = Counter(round(v.Z, 2) for v in shape.Vertices())
    print(f"  vertex z levels: {sorted(zs)}")
    bb = shape.BoundingBox()
    print(f"  bounding box x {bb.xmin:.2f}..{bb.xmax:.2f} y {bb.ymin:.2f}..{bb.ymax:.2f} z {bb.zmin:.2f}..{bb.zmax:.2f}")


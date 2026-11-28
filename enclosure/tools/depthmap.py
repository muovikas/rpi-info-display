"""Draws a model seen straight from the back (-z) as a depth map: the
color tells how far back each part sticks out. Landscape: y to the right.

Usage: .venv/Scripts/python tools/depthmap.py out.png model.stp [model ...]
"""
import sys

import cadquery as cq
import matplotlib

matplotlib.use("Agg")
import matplotlib.pyplot as plt
from matplotlib.collections import PolyCollection

out, paths = sys.argv[1], sys.argv[2:]
polys, depths = [], []
for path in paths:
    shape = cq.importers.importStep(path).val()
    verts, tris = shape.tessellate(0.2, 0.3)
    for a, b, c in tris:
        p = [verts[a], verts[b], verts[c]]
        polys.append([(v.y, v.x) for v in p])
        depths.append(min(v.z for v in p))

# Painter's order: the parts furthest back are drawn last (on top).
order = sorted(range(len(polys)), key=lambda i: -depths[i])
fig, ax = plt.subplots(figsize=(14, 9), dpi=110)
coll = PolyCollection([polys[i] for i in order], array=[depths[i] for i in order],
                      cmap="viridis_r", edgecolors="face", linewidths=0.2)
ax.add_collection(coll)
ax.autoscale()
ax.set_aspect("equal")
ax.invert_xaxis()  # seen from the back
ax.grid(True, alpha=0.3)
ax.set_xlabel("y (mm)"); ax.set_ylabel("x (mm)")
fig.colorbar(coll, label="z (mm), smaller = further back")
fig.savefig(out, bbox_inches="tight")
print("wrote", out)

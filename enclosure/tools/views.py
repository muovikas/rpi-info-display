"""Cuts through the assembly, seen from the side -> out/view_section_*.png
(exact 2D slices; for 3D pictures use tools/render3d.py)

Run:  .venv/Scripts/python tools/views.py   (from the enclosure folder)
"""
import os
import sys

sys.path.insert(0, os.getcwd())

import cadquery as cq
import matplotlib

matplotlib.use("Agg")
import matplotlib.pyplot as plt
from matplotlib.colors import LightSource, to_rgb
from matplotlib.collections import PolyCollection
from mpl_toolkits.mplot3d.art3d import Poly3DCollection
import numpy as np

import enclosure

print("loading models…")
frame = enclosure.make_frame().val()
back = enclosure.make_back().val()
panel = cq.importers.importStep("models/10_1DP-CAPLCD.stp").val()
pi = cq.importers.importStep("models/pi_placed_simple.step").val()

COLORS = {"frame": "#d8d8d0", "back": "#b0b8c0", "panel": "#303438", "pi": "#3c9a4c"}
SHAPES = {"frame": frame, "back": back, "panel": panel, "pi": pi}
light = LightSource(azdeg=315, altdeg=45)


def mesh(shape, offset=(0, 0, 0), tol=0.4):
    verts, tris = shape.tessellate(tol, 0.5)
    v = np.array([(p.x + offset[0], p.y + offset[1], p.z + offset[2]) for p in verts])
    return v[np.array(tris)]


def shade(tris, color):
    """Lambert-like shading from the triangle normals."""
    n = np.cross(tris[:, 1] - tris[:, 0], tris[:, 2] - tris[:, 0])
    n /= np.linalg.norm(n, axis=1, keepdims=True) + 1e-12
    light_dir = np.array([0.4, -0.5, 0.75])
    light_dir /= np.linalg.norm(light_dir)
    k = 0.35 + 0.65 * np.abs(n @ light_dir)
    return np.clip(np.array(to_rgb(color))[None, :] * k[:, None], 0, 1)


def render3d(name, items, elev, azim, title):
    fig = plt.figure(figsize=(13, 9), dpi=100)
    ax = fig.add_subplot(projection="3d")
    # One collection for all parts: matplotlib sorts triangles by depth only
    # within a collection, so separate ones would be drawn in the wrong order.
    all_tris, all_colors = [], []
    for key, offset in items:
        tris = mesh(SHAPES[key], offset)
        all_tris.append(tris)
        all_colors.append(shade(tris, COLORS[key]))
    tris = np.vstack(all_tris)
    ax.add_collection3d(Poly3DCollection(tris, facecolors=np.vstack(all_colors),
                                         edgecolors="none"))
    pts = tris.reshape(-1, 3)
    lo, hi = pts.min(0), pts.max(0)
    ax.set_xlim(lo[0], hi[0]); ax.set_ylim(lo[1], hi[1]); ax.set_zlim(lo[2], hi[2])
    ax.set_box_aspect(hi - lo)
    ax.view_init(elev, azim)
    ax.set_proj_type("ortho")  # no perspective: parallel edges stay parallel
    ax.set_axis_off()
    ax.set_title(title)
    fig.savefig(f"out/{name}", bbox_inches="tight")
    plt.close(fig)
    print("wrote", name)


def section(name, axis, at, title):
    """A 2 mm thick slice of the assembly, seen from the side."""
    fig, ax = plt.subplots(figsize=(13, 6), dpi=100)
    for key, shape in SHAPES.items():
        if axis == "y":
            slab = cq.Solid.makeBox(400, 2, 200, cq.Vector(-200, at - 1, -100))
        else:
            slab = cq.Solid.makeBox(2, 400, 200, cq.Vector(at - 1, -200, -100))
        cut = shape.intersect(slab)
        if not cut.Solids():
            continue
        tris = mesh(cut, tol=0.1)
        # horizontal: x (up in the case) or y; vertical: z (front at top)
        h = 0 if axis == "y" else 1
        polys = tris[:, :, [h, 2]]
        ax.add_collection(PolyCollection(polys, facecolors=COLORS[key], edgecolors=COLORS[key],
                                         linewidths=0.3, label=key))
    ax.autoscale()
    ax.set_aspect("equal")
    ax.set_xlabel(("x: bottom ← → top" if axis == "y" else "y") + " (mm)")
    ax.set_ylabel("z (mm): wall ↓  ↑ front")
    ax.grid(True, alpha=0.3)
    ax.set_title(title)
    handles = [plt.Rectangle((0, 0), 1, 1, color=COLORS[k]) for k in SHAPES]
    ax.legend(handles, list(SHAPES), loc="lower right")
    fig.savefig(f"out/{name}", bbox_inches="tight")
    plt.close(fig)
    print("wrote", name)


section("view_section_power.png", "y", enclosure.PI_POWER_Y,
        "Cut at y = -35: Pi power connector and the cable slot (bottom left)")
section("view_section_middle.png", "y", 0, "Cut at y = 0: top and bottom bosses, posts")
section("view_section_side.png", "x", 62, "Cut at x = 62: posts pressing the panel, side walls")

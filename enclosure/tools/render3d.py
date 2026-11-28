"""Proper 3D pictures of the case (PyVista/VTK, with a depth buffer, so
nothing shows through) -> out/3d_*.png. Run from the enclosure folder.
"""
import os
import sys

sys.path.insert(0, os.getcwd())

import cadquery as cq
import numpy as np
import pyvista as pv

import enclosure


def to_mesh(shape, tol=0.2):
    verts, tris = shape.tessellate(tol, 0.3)
    points = np.array([(v.x, v.y, v.z) for v in verts])
    faces = np.hstack([[3, a, b, c] for a, b, c in tris])
    return pv.PolyData(points, faces)


print("loading models…")
meshes = {
    "frame": to_mesh(enclosure.make_frame().val()),
    "back": to_mesh(enclosure.make_back().val()),
    "panel": to_mesh(cq.importers.importStep("models/10_1DP-CAPLCD.stp").val(), 0.4),
    "pi": to_mesh(cq.importers.importStep("models/pi_placed_simple.step").val()),
}
COLORS = {"frame": "#e8e6dc", "back": "#a9b4bf", "panel": "#2a2e33", "pi": "#3c9a4c"}


def picture(name, parts, camera, title, offsets=None):
    plot = pv.Plotter(off_screen=True, window_size=(1400, 1000))
    plot.set_background("white")
    for key in parts:
        mesh = meshes[key].copy()
        if offsets and key in offsets:
            mesh.translate(offsets[key], inplace=True)
        plot.add_mesh(mesh, color=COLORS[key], smooth_shading=False,
                      specular=0.2, show_edges=False)
    plot.add_text(title, font_size=12, color="black")
    plot.camera_position = camera
    plot.camera.zoom(1.2)
    plot.enable_parallel_projection()
    plot.screenshot(f"out/{name}")
    plot.close()
    print("wrote", name)


# Camera positions: (where the camera is, the point it looks at, which way is up).
# The case hangs with x up and the screen facing +z.
front = [(-260, -330, 420), (0, 0, -10), (1, 0, 0)]
back_view = [(-260, 330, -420), (0, 0, -10), (1, 0, 0)]
picture("3d_front.png", ["frame", "panel"], front, "Front")
picture("3d_inside.png", ["frame", "panel", "pi"], back_view,
        "From the back, back plate removed: panel and Pi in the frame")
picture("3d_back_inside.png", ["back"], front, "Back plate, inside: posts, rim, keyholes")
picture("3d_wall_side.png", ["back"], back_view, "Back plate, wall side")
picture("3d_exploded.png", ["frame", "panel", "pi", "back"],
        [(-420, -520, 380), (0, 0, -20), (1, 0, 0)], "Exploded",
        offsets={"frame": (0, 0, 70), "panel": (0, 0, 30), "back": (0, 0, -50)})

"""Places the Raspberry Pi model on the panel's back and saves a simplified
copy (one box per part), which loads in a second instead of a minute.

The Pi lies component side out (towards the wall) on the panel's four inner
M2.5 standoffs (top at z = -6.6). Its HDMI then faces the panel's HDMI, as
with Waveshare's adapter. Mapping (Pi model -> panel coordinates):
  x = pi_y + 2.95,  y = pi_x - 3.1,  z = -6.6 - pi_z
"""
import cadquery as cq

STANDOFF_TOP = -6.6

pi = cq.importers.importStep("models/raspberry_pi_3_b_plus.stp")
boxes = []
for solid in pi.solids().vals():
    if solid.Volume() < 5:  # resistors, labels…: too small to matter
        continue
    b = solid.BoundingBox()
    # Corners in panel coordinates (the mapping swaps x/y and flips z).
    x0, x1 = b.ymin + 2.95, b.ymax + 2.95
    y0, y1 = b.xmin - 3.1, b.xmax - 3.1
    z0, z1 = STANDOFF_TOP - b.zmax, STANDOFF_TOP - b.zmin
    box = cq.Solid.makeBox(x1 - x0, y1 - y0, z1 - z0, cq.Vector(x0, y0, z0))
    boxes.append(box)

simple = cq.Compound.makeCompound(boxes)
cq.exporters.export(cq.Workplane().add(simple), "models/pi_placed_simple.step")
bb = simple.BoundingBox()
print(f"{len(boxes)} boxes; placed Pi: x {bb.xmin:.1f}..{bb.xmax:.1f}  y {bb.ymin:.1f}..{bb.ymax:.1f}  z {bb.zmin:.1f}..{bb.zmax:.1f}")

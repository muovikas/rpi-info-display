"""What if the Pi 3B is swapped for a Pi 4 later? Places the Pi 4 model on the
same four towers and checks it, its cables and a bigger heatsink against the
printed parts. Nothing here changes the case.

Run:  .venv/Scripts/python tools/try_pi4.py   (from the enclosure folder)
Needs "Raspberry Pi 4 Model B.STEP" in the repo's base folder.
"""
import sys

import cadquery as cq

sys.path.insert(0, ".")
import enclosure as e  # noqa: E402
from enclosure import box  # noqa: E402

# Model -> panel: same towers and same turn as the Pi 3. The model has the
# board's middle at 0, its long side along x, components towards +y, and the
# power edge at +z (that edge faces the bottom of the case).
TOWER_TOP = -6.6
BOARD_BOTTOM = -0.8


def to_panel(b):
    """A model bounding box as (x0, x1, y0, y1, z0, z1) in panel coordinates."""
    return (2.95 - b.zmax, 2.95 - b.zmin, b.xmin - 3.1, b.xmax - 3.1,
            TOWER_TOP - (b.ymax - BOARD_BOTTOM), TOWER_TOP - (b.ymin - BOARD_BOTTOM))


solids = cq.importers.importStep("../Raspberry Pi 4 Model B.STEP").solids().vals()
boxes = [to_panel(s.BoundingBox()) for s in solids if s.Volume() >= 5]

# Measured on the real Pi 3: 32.6 mm from the glass, the model 29.3. Test with
# and without that extra height, as the real Pi 4 stack may be like either.
frame, back = e.make_frame().val(), e.make_back().val()
failures = []


def clash(a, b):
    return sum(s.Volume() for s in a.intersect(b).Solids())


def check(name, shape):
    f, k = clash(shape, frame), clash(shape, back)
    good = f < 1 and k < 1
    print(f"  {name:52s} frame {f:6.1f}  back {k:6.1f} mm3  {'ok' if good else 'CLASH'}")
    if not good:
        failures.append(name)


def find(x0, x1):
    """The solids whose model x range is about this: connectors by position."""
    out = []
    for s in solids:
        b = s.BoundingBox()
        if abs(b.xmin - x0) < 1 and abs(b.xmax - x1) < 1 and b.zmax > 15:
            out.append(to_panel(b))
    return out[0]


usb_c = find(-35.77, -26.83)
hdmi0 = find(-19.75, -13.25)
hdmi1 = find(-6.25, 0.25)
print(f"USB-C power: panel y {usb_c[2]:.1f}..{usb_c[3]:.1f} (cable slot y {e.PI_POWER_Y - e.CABLE_W / 2:.0f}.."
      f"{e.PI_POWER_Y + e.CABLE_W / 2:.0f}), z {usb_c[4]:.1f}..{usb_c[5]:.1f}")
print(f"micro-HDMI: y {hdmi0[2]:.1f}..{hdmi0[3]:.1f} and {hdmi1[2]:.1f}..{hdmi1[3]:.1f}")
for s in solids:
    b = s.BoundingBox()
    if b.xmax > 40:
        p = to_panel(b)
        print(f"Port block: panel x {p[0]:.1f}..{p[1]:.1f}, y to {p[3]:.1f}, z {p[4]:.1f}..{p[5]:.1f}")

print()
for extra in (0.0, 3.3):
    print(f"Pi 4 {extra} mm further from the panel than the model")
    moved = [(b[0], b[1], b[2], b[3], b[4] - extra, b[5] - extra) for b in boxes]
    pi4 = cq.Compound.makeCompound([box(*b) for b in moved])
    bb = pi4.BoundingBox()
    print(f"  footprint x {bb.xmin:.1f}..{bb.xmax:.1f}, y {bb.ymin:.1f}..{bb.ymax:.1f}; deepest z {bb.zmin:.2f}: "
          f"{bb.zmin - e.Z_BACK:.2f} mm to the plate")
    check("the board and its parts", pi4)

    # USB-C power plug (11.2 x 6.2 mm, measured; ~25 mm long) and cable, straight
    # out through the slot.
    y = (usb_c[2] + usb_c[3]) / 2
    z = (usb_c[4] + usb_c[5]) / 2 - extra
    plug = box(usb_c[0] - 25, usb_c[0], y - 5.6, y + 5.6, z - 3.1, z + 3.1)
    cable = box(-e.OUT_X - 5, usb_c[0] - 25, y - 2.5, y + 2.5, z - 2.5, z + 2.5)
    check("USB-C power plug and cable", plug.fuse(cable))

    # Micro-HDMI: plug ~20 mm with its boot, then a thin cable curving towards
    # the panel: room for the loop down to the bottom wall's inside.
    y = (hdmi0[2] + hdmi0[3]) / 2
    z = (hdmi0[4] + hdmi0[5]) / 2 - extra
    check("micro-HDMI plug + 40 mm cable loop",
          box(-e.IN_X + 0.5, hdmi0[0], y - 7, y + 7, z - 6, z + 6))

    # Touch USB: a USB-A plug with its boot, ~40 mm, in either Pi 4 USB port.
    for s in solids:
        b = s.BoundingBox()
        if b.xmax > 40 and b.zmin > -8:  # the two USB blocks, not Ethernet
            p = to_panel(b)
            check(f"USB-A plug + boot at x {p[0]:.0f}..{p[1]:.0f}",
                  box(p[0] + 1, p[1] - 1, p[3], p[3] + 40, p[4] - extra + 1, p[5] - extra - 1))

    # A heatsink on the SoC, as tall as fits under the back plate with 2 mm air.
    soc = next(to_panel(s.BoundingBox()) for s in solids
               if abs(s.BoundingBox().xmin + 20.55) < 0.5 and s.BoundingBox().ymax < 4)
    top = soc[4] - extra  # the SoC's outer face
    room = top - e.Z_BACK - 2.0
    cx, cy = (soc[0] + soc[1]) / 2, (soc[2] + soc[3]) / 2
    print(f"  SoC at panel ({cx:.1f}, {cy:.1f}): a heatsink can be {room:.1f} mm tall with 2 mm of air")
    check(f"heatsink 40 x 30 mm, {room:.0f} mm tall", box(cx - 15, cx + 15, cy - 20, cy + 20, top - room, top))
    print()

print("NO COLLISIONS" if not failures else f"COLLISIONS: {failures}")

"""Checks that the case can be assembled, step by step, and that everything
fits when it is.

A part can fit perfectly in its final place and still never get there: it
must also have a free path. So each assembly step (README "Assembly") is
checked twice: the path (the part moving in, as a straight push) and the
final position.

Loads the vendor models (models/, see README.md) and reports the volume
where two things overlap; anything above 1 mm³ is a real clash (tiny values
come from surfaces that just touch).
Run:  .venv/Scripts/python check_fit.py   (exit code 1 if anything fails)
"""
import sys

import cadquery as cq

import enclosure as e
from enclosure import box, cylinder

panel = cq.importers.importStep("models/10_1DP-CAPLCD.stp").val()
pi = cq.importers.importStep("models/pi_placed_simple.step").val()
frame = e.make_frame().val()
back = e.make_back().val()

# The real glass, measured with a caliper (the vendor model is 0.5 mm smaller).
glass = box(-e.GLASS_X, e.GLASS_X, -e.GLASS_Y, e.GLASS_Y, e.GLASS_FRONT - 1.1, e.GLASS_FRONT)
# The Pi's real depth (measured 32.6 mm; the model says 29.3), over its footprint.
pb = pi.BoundingBox()
pi_real = box(pb.xmin, pb.xmax, pb.ymin, pb.ymax, e.PI_BACK, pb.zmax)
# The micro-USB power plug (10.3 x 6.7 mm, ~25 mm long with its boot) in the
# Pi's connector (model: x -26.4, y -35, z -10.8..-7.4), and its cable
# (~5 mm) running straight out through the bottom wall.
PLUG_X, PLUG_Z = -26.4, -9.1
plug = box(PLUG_X - 25, PLUG_X, e.PI_POWER_Y - 5.15, e.PI_POWER_Y + 5.15, PLUG_Z - 3.35, PLUG_Z + 3.35)
cable = box(-e.OUT_X - 5, PLUG_X - 25, e.PI_POWER_Y - 2.5, e.PI_POWER_Y + 2.5, PLUG_Z - 2.5, PLUG_Z + 2.5)
FAR_BEHIND = e.Z_BACK - e.BACK_T - 60  # where parts start before being pushed in

failures = []


def overlap(a, b):
    clash = a.intersect(b)
    return [s for s in clash.Solids() if s.Volume() >= 1]


def check(name, a, b):
    """a and b must not overlap."""
    clashes = overlap(a, b)
    volume = sum(s.Volume() for s in clashes)
    print(f"  {name:44s} {'ok' if not clashes else f'CLASH {volume:.0f} mm³'}")
    for s in clashes:
        bb = s.BoundingBox()
        print(f"      at x {bb.xmin:.1f}..{bb.xmax:.1f} y {bb.ymin:.1f}..{bb.ymax:.1f} z {bb.zmin:.1f}..{bb.zmax:.1f}")
    if clashes:
        failures.append(name)


def pushed_in_from_behind(shape):
    """Everything a shape passes through when pushed straight forward (+z)
    from far behind into its place: its outline, extruded backwards. Exact
    for a straight push, as long as nothing in the shape reaches further
    forward behind another part of itself (true for these simple shapes)."""
    bb = shape.BoundingBox()
    column = box(bb.xmin, bb.xmax, bb.ymin, bb.ymax, FAR_BEHIND, bb.zmax)
    return column


def sweep(shape, start_dz, step=0.8):
    """The shape at every position from start_dz behind its place up to its
    place (a straight push forward), as one compound."""
    positions, dz = [], start_dz
    while dz < 0:
        positions.append(shape.translate(cq.Vector(0, 0, dz)))
        dz += step
    positions.append(shape)
    return cq.Compound.makeCompound(positions)


def check_solid_around(name, x, y, r_in, r_out, z0, z1):
    """A ring of plastic (r_in..r_out) around a hole must be all there."""
    ring = cylinder(x, y, r_out, z0, z1).cut(cylinder(x, y, r_in, z0 - 1, z1 + 1))
    missing = ring.Volume() - sum(s.Volume() for s in ring.intersect(frame).Solids())
    print(f"  {name:44s} {'ok' if missing < 1 else f'only partly there: {missing:.0f} mm³ missing'}")
    if missing >= 1:
        failures.append(name)


print("1. Heat-set inserts pressed into the frame from the back")
for x, y in e.BOSSES:
    tool = cylinder(x, y, e.INSERT_D / 2 + 3, FAR_BEHIND, e.Z_BACK)  # soldering iron + insert
    check(f"iron reaches the hole at ({x:.0f}, {y:.0f})", tool, frame)
    # 1.5 mm of plastic all round the hole, its whole depth: the melted-in
    # insert pushes plastic outwards, and a thin wall would bulge.
    check_solid_around(f"1.5 mm plastic around the hole at ({x:.0f}, {y:.0f})", x, y,
                       e.INSERT_D / 2, e.INSERT_D / 2 + 1.5, e.Z_BACK, e.Z_BACK + e.INSERT_DEPTH)

print("2. Panel (glass, Pi on its back, power plug in) pushed into the frame")
# The glass is the widest part and everything else of the panel and the
# Pi is inside its outline, so the glass's column covers them all.
assert pb.xmin > -e.GLASS_X and pb.xmax < e.GLASS_X and pb.ymin > -e.GLASS_Y and pb.ymax < e.GLASS_Y
check("path: glass outline from behind vs frame", pushed_in_from_behind(glass), frame)
check("path: plug and cable from behind vs frame", pushed_in_from_behind(plug.fuse(cable)), frame)
check("in place: glass vs frame", glass, frame)
check("in place: panel model vs frame", panel, frame)
check("in place: Pi model vs frame", pi, frame)
check("in place: plug and cable vs frame", plug.fuse(cable), frame)

print("3. Back plate pushed on from behind (rim inside the frame)")
moving = sweep(back, -(e.RIM_H + e.FOAM + 6))  # the last part of the push
check("path: back plate vs frame", moving, frame)
check("in place: back plate vs frame", back, frame)
check("in place: back plate vs panel model", back, panel)
check("in place: back plate vs Pi model", back, pi)
check("in place: back plate vs Pi at its real depth", back, pi_real)
check("in place: back plate vs plug and cable", back, plug.fuse(cable))
# Foam pads: the real gap between each post tip and what it meets on the
# panel's back. 3 mm pads, squeezed 0.5-1.5 mm with print tolerances.
tip = e.PANEL_BACK - e.FOAM
for x, y in e.POSTS:
    under = panel.intersect(cylinder(x, y, e.POST_R, tip - 10, e.GLASS_FRONT))
    gap = min(s.BoundingBox().zmin for s in under.Solids()) - tip
    good = 1.5 <= gap <= 2.5
    print(f"  {f'foam gap at post ({x:.0f}, {y:.0f})':44s} {gap:.2f} mm {'ok' if good else 'WRONG for 3 mm pads'}")
    if not good:
        failures.append(f"foam gap at post ({x:.0f}, {y:.0f})")
print(f"  Pi {e.PI_BACK:.1f} (measured), back plate inside {e.Z_BACK:.1f}: {e.INSIDE_GAP} mm free")

# On a shelf the power cable bends inside the case (15 mm radius) and leaves
# backwards through the notch in the back plate.
BEND_R = 15.0
BEND_START = PLUG_X - 25 - 8.6  # just past the plug's boot
EXIT_X = BEND_START - BEND_R
path = (cq.Workplane("XZ", origin=(0, e.PI_POWER_Y, 0))
        .moveTo(PLUG_X - 25, PLUG_Z).lineTo(BEND_START, PLUG_Z)
        .threePointArc((BEND_START - BEND_R * 0.7071, PLUG_Z - BEND_R * 0.2929),
                       (EXIT_X, PLUG_Z - BEND_R))
        .lineTo(EXIT_X, e.Z_BACK - e.BACK_T - 5))
rear_cable = (cq.Workplane("YZ", origin=(PLUG_X - 25, e.PI_POWER_Y, PLUG_Z))
              .circle(2.5).sweep(path).val())
check("in place: cable bent out backwards vs frame", rear_cable, frame)
check("in place: cable bent out backwards vs back", rear_cable, back)
check("in place: cable bent out backwards vs Pi", rear_cable, pi_real)
check("in place: cable bent out backwards vs panel", rear_cable, panel)

print("4. M3 screws through the back plate into the inserts")
for x, y in e.BOSSES:
    screw = cylinder(x, y, 1.5, e.Z_BACK - e.BACK_T - 1, e.Z_BACK + e.INSERT_DEPTH - 1)
    check(f"screw at ({x:.0f}, {y:.0f}) vs frame, back, panel, Pi",
          screw, cq.Compound.makeCompound([frame, back, panel, pi]))

print("5. Hung on two 3M Claws in the keyholes: pushed flat onto the hooks, then slid down")
# The whole hook, not just the Claw's plate: it stands 5.4 mm out of the wall
# and must get through the back plate with the case held flat against the
# wall (no tilting), then the case slides down until it rests on the hook.
# The first case's Claw pockets passed a check of the plate alone, and the
# hook could only go in with the case tilted.
# The case rests on the Claw's 1 mm plate, so its wall side is that far out.
wall = e.Z_BACK - e.BACK_T
case_parts = cq.Compound.makeCompound([back, frame, pi_real])
xs = [h for h, _ in e.CLAW_HOOK]
reach = max(d for _, d in e.CLAW_HOOK)


def claw_hook(c, y):
    """The hook with the Claw's lower edge at x = c, in case coordinates."""
    z0 = wall - e.CLAW_PLATE_T
    half = e.CLAW_HOOK_W / 2
    return (cq.Workplane("XZ", origin=(0, y + half, 0))
            .polyline([(c + h, z0 + d) for h, d in e.CLAW_HOOK]).close()
            .extrude(2 * half).val())


def push_path(c, y):
    """Everything the hook passes through while the case is pushed flat onto it."""
    half = e.CLAW_HOOK_W / 2
    return box(c + min(xs), c + max(xs), y - half, y + half, FAR_BEHIND, wall - e.CLAW_PLATE_T + reach)


STEP = 0.25
slot_play = (e.KEYHOLE_SLOT_W - e.CLAW_HOOK_W) / 2 - 0.2  # less first-layer spread (bed side)
for kx, ky in e.KEYHOLES:
    for dy in (-slot_play, 0.0, slot_play):
        y = ky + dy
        # The lowest place the hook can go in, as low as possible to leave
        # the most room for sliding down.
        c = kx - e.KEYHOLE_HEAD_D / 2 - max(xs)
        while overlap(push_path(c, y), case_parts) and c < kx + e.KEYHOLE_SLIDE:
            c += STEP
        if c >= kx + e.KEYHOLE_SLIDE:
            failures.append(f"Claw hook can't go in at keyhole ({kx:.0f}, {ky:.0f})")
            print(f"  FAIL  hook at y {y:.1f}: no place where it goes in flat")
            continue
        # Slide the case down (the hook moves up the slot) until it rests.
        slide = 0.0
        while not overlap(claw_hook(c + slide + STEP, y), case_parts) and slide < 30:
            slide += STEP
        slot_top = kx + e.KEYHOLE_SLIDE + e.KEYHOLE_SLOT_W / 2
        over = c + slide + max(xs) - slot_top  # how far the hook's tip reaches over the plastic
        good = slide >= 1.0 and over >= 1.0
        if not good:
            failures.append(f"Claw hook doesn't catch at keyhole ({kx:.0f}, {ky:.0f})")
        print(f"  {'ok  ' if good else 'FAIL'}  hook at y {y:.1f}: goes in flat, slides {slide:.1f} mm, "
              f"tip {over:.1f} mm over the slot's end")
        if dy == 0:
            claw_top = c + slide + e.CLAW_PLATE_H
print(f"  wall marks: 2 Claws {2 * abs(e.KEYHOLES[0][1]):.0f} mm apart (±{slot_play:.1f}), level, "
      f"top edges {e.OUT_X - claw_top:.1f} mm below the case's top")

print("ASSEMBLY OK" if not failures else f"ASSEMBLY PROBLEMS: {len(failures)} check(s) failed")
sys.exit(1 if failures else 0)

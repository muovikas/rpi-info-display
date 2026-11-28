"""Wall case for the info display: Waveshare 10.1DP-CAPLCD with a
Raspberry Pi 3B on its back.

Two printed parts:
  frame  front lip over the glass edge + walls with vent slots (top, sides,
         bottom) and a cable slot (bottom). Prints face down: no supports.
  back   plate against the wall: vent slots over the Pi (they matter on a shelf),
         a notch for the cables, two keyholes (for wall screws or 3M Claws), posts
         that press the panel against the lip (with foam pads), and a rim
         that fits inside the frame. Screwed to the frame with M3 screws
         (countersunk) into heat-set inserts.

Coordinates are the panel model's (models/10_1DP-CAPLCD.stp), in mm:
  x  up (the edge with the panel's connectors, x < 0, is the bottom)
  y  sideways
  z  out of the screen (glass front at z = 4.8, the wall behind at z < 0)

Run:  .venv/Scripts/python enclosure.py   -> out/*.stl, out/*.step (panel
      coordinates, for the checks and pictures) and out/info-display-case.zip
      (the parts placed for printing + notes, for the print service)
"""
import cadquery as cq

# ---------- The panel and the Pi (STEP models, checked with a caliper) ----------
GLASS_X = 73.6  # half of the glass height (measured 147.2)
GLASS_Y = 119.75  # half of the glass width (measured 239.5)
GLASS_FRONT = 4.8  # front face of the glass
PANEL_BACK = 0.1  # back of the LCD module, flat near the edges
PI_BACK = GLASS_FRONT - 32.6  # deepest part of the Pi: measured 32.6 mm behind the glass
                              # front (the model says 29.3)
PI_POWER_Y = -35.0  # the Pi's power connector, facing the bottom

# ---------- Fits and printing ----------
# Gap between the glass and the walls, per side. The plastic shrinks and the
# glass doesn't, so a longer side needs more: these leave 0.2 mm at 0.8 %
# shrinkage, the top of PETG's published range (DESIGN_RULES.md, rule D1).
GLASS_CLEAR_Y = 1.2  # the long way
GLASS_CLEAR_X = 0.8  # the short way
RIM_CLEAR = 0.5  # back plate's rim inside the frame: both parts shrink alike
WALL = 2.4  # side walls (6 lines of a 0.4 mm nozzle)
# Top and bottom walls are thick enough to hold the heat-set inserts inside
# them: 1.5 mm of plastic, the 4.0 mm hole, 1.5 mm of plastic. The panel is
# pushed in from the back, so nothing may stand inside the glass's outline
# (check_fit.py checks that path).
WALL_X = 7.0
LIP = 1.6  # thickness of the front lip
# How much of the glass edge the lip covers. The picture starts 5 mm in from
# the long edges and 10 mm from the short ones. The panel can sit off-centre
# by the gap above, and the lip must not hide the picture from an angle.
LIP_OVERLAP_X = 2.5  # top and bottom (long) edges
LIP_OVERLAP_Y = 7.0  # left and right (short) edges
INSIDE_GAP = 2.4  # free space behind the Pi
CORNER_R = 3.0  # rounding of the outer corners
FRONT_CHAMFER = 1.0  # bevel on the front edge (also hides "elephant's foot")

# ---------- Screws ----------
INSERT_D = 4.0  # hole for the M3 heat-set inserts (Mintion M3 x 5.7 x 4.6 mm)
# Hole depth: the insert (~5.7 mm) sits at the top; the extra depth below
# takes the tip of a longer screw (M3x10 reaches 7 mm into the wall) and
# the plastic pushed down when melting the insert in.
INSERT_DEPTH = 9.0
SCREW_D = 3.6  # M3 clearance hole in the back plate: room for the frame and
               # the plate to shrink a little differently (rule D3)
SCREW_HEAD_D = 6.4  # M3 countersunk head (DIN 7991: 6 mm, DIN 965 Phillips: 5.5 mm)

# ---------- Back plate ----------
BACK_T = 3.0  # plate thickness
RIM_H = 2.0  # rim that fits inside the frame
RIM_T = 1.6
# Gap between the post tips and the panel's back, for 3 mm soft foam pads:
# squeezed by 1 mm, or 0.5-1.5 mm with a print service's tolerances, so
# they always press but never bottom out.
FOAM = 2.0
POST_R = 5.0  # posts 10 mm across, for 10 mm pads
# Sized for 4–5 mm wall screws (up to M5) with heads 8–10 mm across.
KEYHOLE_HEAD_D = 11.0  # the screw head goes through this
KEYHOLE_SLOT_W = 6.0  # the screw shank slides in this: room for an M5 after
                      # the first layer's spread (rule D4), and an 8 mm head stays on
KEYHOLE_SLIDE = 10.0  # how far the case slides down onto the screws

# ---------- 3M Claw (7 kg): hangs in the same keyholes ----------
# Not part of the case: the Claw's shape, for check_fit.py. Its hook stands
# out of the wall and points up; it goes in at a keyhole's round hole with
# the case flat against the wall, then the case slides down onto it. (The
# first case had pockets shaped like the Claw template instead: the hook
# could only get in with the case tilted, so they were removed.)
# From "3M Claw template.stl", not measured: the template's hook slot made
# 0.2 mm smaller all round. Side view, (height from the Claw's lower edge,
# distance from the wall).
CLAW_HOOK = [(18.7, 1.0), (18.7, 5.4), (30.8, 5.4), (30.8, 4.7), (23.7, 1.7), (23.7, 1.0)]
CLAW_HOOK_W = 4.0
CLAW_PLATE_T = 1.0  # its plate, 23 mm tall, between the wall and the case
CLAW_PLATE_H = 23.0

# ---------- Vents and cable ----------
VENT_W = 3.0
VENT_PITCH = 7.0
# Cable slot in the bottom wall, below the Pi's power connector. The panel's
# USB-C power is right behind it, so both cables come out here side by side.
# The slot reaches almost to the panel, so the plugs point straight out
# through it and the cables bend outside the case.
CABLE_W = 14.0
CABLE_TOP = -1.0  # front end of the slot, just behind the panel's back
# Vent slots in the back plate over the Pi (or a Pi 4 with heatsink and fan,
# which can draw cool air straight in). On a wall they are simply closed by
# the wall; on a shelf they are the case's main inlet. Along x (up), so the
# ribs between them run the way the case hangs. The cross bar between the two
# rows stiffens the ribs and is placed clear of a Pi 4's fan (SoC at x 7.5).
BACK_VENT_N = 6  # slots each side of the middle: 13 in all
BACK_VENT_ROWS = [(-27.0, -12.0), (-8.0, 31.0)]  # x range of each row
# On a shelf the cables can't go straight down, so the back plate has a notch
# in line with the cable slot: they bend inside the case and leave backwards.
CABLE_NOTCH_TOP = -69.4  # how far up the notch reaches

# ---------- Derived sizes ----------
IN_X = GLASS_X + GLASS_CLEAR_X  # inside of the walls
IN_Y = GLASS_Y + GLASS_CLEAR_Y
OUT_X = IN_X + WALL_X
OUT_Y = IN_Y + WALL
Z_FRONT = GLASS_FRONT + LIP
Z_BACK = PI_BACK - INSIDE_GAP  # where frame and back plate meet
VENT_Z = (Z_BACK + 2, -6.0)  # vent slots between these depths

# Screw positions: in the middle of the thick top and bottom walls, near
# the corners and in the middle of each edge.
_BX = IN_X + WALL_X / 2
_BY = IN_Y - 6.0
BOSSES = [(sx * _BX, sy * _BY) for sx in (1, -1) for sy in (1, -1)] + [(_BX, 0), (-_BX, 0)]
KEEP_CLEAR = INSERT_D / 2 + 2  # no vent slot closer than this to a screw hole
# Posts pressing the panel's back near its edges, clear of the Pi and the
# HDMI/USB adapters below the Pi (bottom middle).
POSTS = [(58, 95), (58, 0), (58, -95), (-58, 95), (-58, 45), (-58, -95)]
# Keyholes for the wall screws or Claws, in the upper half, 160 mm apart.
KEYHOLES = [(40.0, 80.0), (40.0, -80.0)]


def box(x0, x1, y0, y1, z0, z1):
    """A box between two corners (CadQuery's makeBox takes a corner + size)."""
    return cq.Solid.makeBox(x1 - x0, y1 - y0, z1 - z0, cq.Vector(x0, y0, z0))


def cylinder(x, y, r, z0, z1):
    return cq.Solid.makeCylinder(r, z1 - z0, cq.Vector(x, y, z0))


def outline(z0, z1):
    """The case's outer shape between two depths, with rounded corners."""
    return (
        cq.Workplane("XY", origin=(0, 0, z0))
        .rect(2 * OUT_X, 2 * OUT_Y)
        .extrude(z1 - z0)
        .edges("|Z")
        .fillet(CORNER_R)
    )


def make_frame():
    frame = outline(Z_BACK, Z_FRONT).faces(">Z").edges().chamfer(FRONT_CHAMFER)
    # Inside: room for the glass and everything behind it.
    frame = frame.cut(box(-IN_X, IN_X, -IN_Y, IN_Y, Z_BACK, GLASS_FRONT))
    # The window: the lip covers LIP_OVERLAP_X/_Y of the glass edges.
    ox, oy = GLASS_X - LIP_OVERLAP_X, GLASS_Y - LIP_OVERLAP_Y
    frame = frame.cut(box(-ox, ox, -oy, oy, GLASS_FRONT - 1, Z_FRONT + 1))

    # Holes for the heat-set inserts, in the back edge of the thick walls.
    for x, y in BOSSES:
        frame = frame.cut(cylinder(x, y, INSERT_D / 2, Z_BACK - 1, Z_BACK + INSERT_DEPTH))

    # Vent slots: along the depth (z), so each slot's top edge is a short
    # 3 mm bridge when printing face down.
    z0, z1 = VENT_Z
    # Top and bottom walls: warm air rises out of the top, cool air comes in
    # at the bottom (a chimney). Clear of the screw holes and the cable slot.
    for i in range(-14, 15):
        y = i * VENT_PITCH
        if any(abs(y - by) < KEEP_CLEAR + VENT_W / 2 for _, by in BOSSES) or abs(y) > IN_Y - 12:
            continue
        frame = frame.cut(box(IN_X - 1, OUT_X + 1, y - VENT_W / 2, y + VENT_W / 2, z0, z1))
        if abs(y - PI_POWER_Y) > CABLE_W / 2 + VENT_W / 2 + 3:
            frame = frame.cut(box(-OUT_X - 1, -IN_X + 1, y - VENT_W / 2, y + VENT_W / 2, z0, z1))
    for i in range(-7, 9):  # both sides
        x = i * VENT_PITCH
        for y0, y1 in ((IN_Y - 1, OUT_Y + 1), (-OUT_Y - 1, -IN_Y + 1)):
            frame = frame.cut(box(x - VENT_W / 2, x + VENT_W / 2, y0, y1, z0, z1))

    # Cable slot in the bottom wall, open to the back edge.
    frame = frame.cut(box(-OUT_X - 1, -IN_X + 1, PI_POWER_Y - CABLE_W / 2,
                          PI_POWER_Y + CABLE_W / 2, Z_BACK - 1, CABLE_TOP))
    return frame


def make_back():
    back = outline(Z_BACK - BACK_T, Z_BACK)

    # Rim inside the frame's walls, cut away at the cable slot.
    rx, ry = IN_X - RIM_CLEAR, IN_Y - RIM_CLEAR
    rim = box(-rx, rx, -ry, ry, Z_BACK, Z_BACK + RIM_H).cut(
        box(-rx + RIM_T, rx - RIM_T, -ry + RIM_T, ry - RIM_T, Z_BACK - 1, Z_BACK + RIM_H + 1))
    rim = rim.cut(box(-OUT_X, -IN_X + 5, PI_POWER_Y - CABLE_W / 2,
                      PI_POWER_Y + CABLE_W / 2, Z_BACK - 1, Z_BACK + RIM_H + 1))
    back = back.union(rim)

    # Posts that hold the panel against the lip (foam pads on top).
    for x, y in POSTS:
        back = back.union(cylinder(x, y, POST_R, Z_BACK, PANEL_BACK - FOAM))

    # Screw holes, countersunk on the wall side so the plate lies flat.
    wall_side = Z_BACK - BACK_T
    sink = (SCREW_HEAD_D - SCREW_D) / 2  # 90° countersink: depth = radius step
    for x, y in BOSSES:
        back = back.cut(cylinder(x, y, SCREW_D / 2, wall_side - 1, Z_BACK + 1))
        back = back.cut(cq.Solid.makeCone(SCREW_HEAD_D / 2, SCREW_D / 2, sink,
                                          cq.Vector(x, y, wall_side)))

    # Keyholes: the screw head (or the Claw's hook) goes in at the round
    # hole, then the case slides down, so the shank (or hook) moves up into
    # the slot. They go straight through the plate, so nothing needs tilting.
    for x, y in KEYHOLES:
        back = back.cut(cylinder(x, y, KEYHOLE_HEAD_D / 2, wall_side - 1, Z_BACK + 1))
        back = back.cut(box(x, x + KEYHOLE_SLIDE, y - KEYHOLE_SLOT_W / 2,
                            y + KEYHOLE_SLOT_W / 2, wall_side - 1, Z_BACK + 1))
        back = back.cut(cylinder(x + KEYHOLE_SLIDE, y, KEYHOLE_SLOT_W / 2,
                                 wall_side - 1, Z_BACK + 1))

    # Vent slots over the Pi. Straight through a plate printed flat: no bridges.
    for i in range(-BACK_VENT_N, BACK_VENT_N + 1):
        y = i * VENT_PITCH
        for x0, x1 in BACK_VENT_ROWS:
            back = back.cut(box(x0, x1, y - VENT_W / 2, y + VENT_W / 2, wall_side - 1, Z_BACK + 1))

    # Notch at the bottom edge for cables leaving backwards (shelf use).
    back = back.cut(box(-OUT_X - 1, CABLE_NOTCH_TOP, PI_POWER_Y - CABLE_W / 2,
                        PI_POWER_Y + CABLE_W / 2, wall_side - 1, Z_BACK + RIM_H + 1))
    return back


def on_bed(part, face_down):
    """The part as it lies on the print bed: face_down is "front" (the frame,
    turned over) or "wall" (the back plate, already that way), moved so it
    lies on z = 0, centred."""
    if face_down == "front":
        part = part.rotate((0, 0, 0), (1, 0, 0), 180)
    bb = part.val().BoundingBox()
    # The lowest point from the mesh: CAD bounding boxes are slightly too big.
    zmin = min(v.z for v in part.val().tessellate(0.05, 0.1)[0])
    return part.translate((-bb.center.x, -bb.center.y, -zmin))


PRINT_NOTES = """Wall case for a 10.1" display - print notes
============================================

Parts (one of each):
  frame   {frame}
  back    {back}
  Needs a print bed of at least 256 x 256 mm (e.g. Bambu Lab A1). One part
  per plate.

Files: extract the zip first, then open in a slicer on a computer:
  frame.3mf, back.3mf   Bambu Studio, OrcaSlicer, PrusaSlicer (File > Import)
  frame.stl, back.stl   the same parts for any other slicer
  frame.step, back.step CAD files, if needed
(The Bambu Handy phone app cannot open these; it prints sliced files only.)

Material:  PETG, matte black (ASA only on an enclosed printer)
Plate:     textured PEI (gives the front face a matte texture)
Layers:    0.2 mm
Walls:     3-4 perimeters (0.4 mm nozzle)
Infill:    15-20 %
Supports:  none
Brim:      frame 3-4 mm (no more: the bed is 256 mm, the frame 247 mm);
           back none
Cooling:   part fan 30-50 %, no draft; let the frame cool on the bed.
           The frame is tall with a narrow footprint: the first one,
           printed without a brim, bent at the corners after cooling.

Orientation (the files are already placed this way, lying on z = 0;
don't auto-orient):
  frame - front face down (the side with the window opening on the bed)
  back  - flat plate side down (the side with the keyholes on the bed)

The fits allow for PETG shrinking up to 0.8 %. Please do not scale the parts,
and tell the owner if you use a different material.
"""


def export_3mf(part, name, path):
    """The part as a 3MF file (Bambu Studio's and PrusaSlicer's own format),
    in mm, keeping its placement. Written here rather than with CadQuery's
    exporter, which numbers the object 0 (the 3MF standard starts at 1)."""
    import zipfile

    vertices, triangles = part.val().tessellate(0.05, 0.1)
    # Each face comes with its own copy of its corner points; merge equal
    # points so neighbouring faces share edges (a closed mesh, which the
    # slicer doesn't need to repair).
    index, points, remap = {}, [], []
    for v in vertices:
        key = (round(v.x, 4), round(v.y, 4), round(v.z, 4))
        if key not in index:
            index[key] = len(points)
            points.append(key)
        remap.append(index[key])
    tris = [(remap[a], remap[b], remap[c]) for a, b, c in triangles]
    tris = [t for t in tris if len(set(t)) == 3]  # drop triangles squashed to a line
    vs = "".join(f'<vertex x="{x}" y="{y}" z="{z}"/>' for x, y, z in points)
    ts = "".join(f'<triangle v1="{a}" v2="{b}" v3="{c}"/>' for a, b, c in tris)
    head = '<?xml version="1.0" encoding="UTF-8"?>\n'
    model = (head +
             '<model unit="millimeter" xml:lang="en-US" '
             'xmlns="http://schemas.microsoft.com/3dmanufacturing/core/2015/02">'
             f'<resources><object id="1" name="{name}" type="model"><mesh>'
             f'<vertices>{vs}</vertices><triangles>{ts}</triangles>'
             '</mesh></object></resources><build><item objectid="1"/></build></model>')
    with zipfile.ZipFile(path, "w", zipfile.ZIP_DEFLATED) as z:
        z.writestr("[Content_Types].xml",
                   head +
                   '<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">'
                   '<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>'
                   '<Default Extension="model" ContentType="application/vnd.ms-package.3dmanufacturing-3dmodel+xml"/>'
                   '</Types>')
        z.writestr("_rels/.rels",
                   head +
                   '<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">'
                   '<Relationship Target="/3D/3dmodel.model" Id="rel0" '
                   'Type="http://schemas.microsoft.com/3dmanufacturing/2013/01/3dmodel"/>'
                   '</Relationships>')
        z.writestr("3D/3dmodel.model", model)


def size(part):
    bb = part.val().BoundingBox()
    return f"{bb.xlen:.1f} x {bb.ylen:.1f} x {bb.zlen:.1f} mm"


def test_piece(part, x0, x1, y0, y1):
    """A corner of a part, for a quick test print of the fit."""
    return part.intersect(cq.Workplane().add(box(x0, x1, y0, y1, -100, 100)))


if __name__ == "__main__":
    import os

    os.makedirs("out", exist_ok=True)
    frame = make_frame()
    back = make_back()
    parts = {
        "frame": frame,
        "back": back,
        # Upper right corner (seen from the front): lip, glass fit, insert hole, vents.
        "test_frame_corner": test_piece(frame, 40, OUT_X + 1, 80, OUT_Y + 1),
        "test_back_corner": test_piece(back, 40, OUT_X + 1, 60, OUT_Y + 1),
    }
    for name, part in parts.items():
        cq.exporters.export(part, f"out/{name}.stl", tolerance=0.05, angularTolerance=0.1)
        cq.exporters.export(part, f"out/{name}.step")
        print(f"{name:18s} {size(part)}")

    # For the print service: the two parts turned the way they print, as 3MF
    # (Bambu Studio, PrusaSlicer), STL (any slicer) and STEP, and the notes,
    # in one zip. Not the test corners: a service may
    # print (and charge for) everything it gets.
    import zipfile

    os.makedirs("out/print", exist_ok=True)
    placed = {"frame": on_bed(frame, "front"), "back": on_bed(back, "wall")}
    with zipfile.ZipFile("out/info-display-case.zip", "w", zipfile.ZIP_DEFLATED) as z:
        z.writestr("PRINT-NOTES.txt", PRINT_NOTES.format(
            frame=size(placed["frame"]), back=size(placed["back"])))
        for name, part in placed.items():
            export_3mf(part, name, f"out/print/{name}.3mf")
            for file in (f"{name}.stl", f"{name}.step"):
                cq.exporters.export(part, f"out/print/{file}", tolerance=0.05, angularTolerance=0.1)
            for file in (f"{name}.3mf", f"{name}.stl", f"{name}.step"):
                z.write(f"out/print/{file}", file)
    print("out/info-display-case.zip: the parts placed for printing + PRINT-NOTES.txt")

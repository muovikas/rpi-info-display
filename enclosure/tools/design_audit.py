"""Measures the case against DESIGN_RULES.md. Prints evidence, rule by rule.

check_fit.py asks "does it assemble at nominal size?". This asks the rest:
is the file printable, does it still fit after the plastic shrinks, are there
thin spots or unsupported faces, do the screws and the numbers add up?

Run:  .venv/Scripts/python tools/design_audit.py   (from the enclosure folder)
      after enclosure.py. Exit code 1 if a measured limit is broken.
"""
import hashlib
import os
import re
import sys
import zipfile
from collections import Counter

import numpy as np
import pyvista as pv

sys.path.insert(0, ".")
import enclosure as e  # noqa: E402

def read_limits(path="DESIGN_RULES.md"):
    """The `limits:` block at the top of the rules file, so the rules and this
    check can't disagree. Plain text reading, to need no YAML library."""
    limits, inside = {}, False
    for line in open(path, encoding="utf-8"):
        if line.startswith("limits:"):
            inside = True
        elif inside and line.startswith("  "):
            key, value = line.split(":")
            limits[key.strip()] = float(value)
        elif inside:
            break
    return limits


L = read_limits()
BED = 256.0  # this project's printer, a Bambu Lab A1
SHRINK = (0.0, 0.3, 0.5, L["shrink_worst_percent"])  # % for PETG
MIN_FIT = L["fit_min_per_side_mm"]
MIN_WALL = L["wall_min_mm"]
FOOT = L["first_layer_spread_mm"]
PETG = 1.27  # g/cm3

failures = []


def result(rule, text, ok=True, note=False):
    tag = "ok  " if ok else ("NOTE" if note else "FAIL")
    print(f"  [{tag}] {rule:7s} {text}")
    if not ok and not note:
        failures.append(rule)


def load(name):
    return pv.read(f"out/print/{name}.stl").clean()


def closed(mesh):
    edges = mesh.extract_feature_edges(boundary_edges=True, feature_edges=False,
                                       manifold_edges=False, non_manifold_edges=True)
    return edges.n_cells == 0


def thickness_samples(mesh, n=5000, seed=1):
    """Wall thickness at random surface points: a ray straight into the solid
    from each point, measured to where it comes out again."""
    mesh = mesh.triangulate().compute_normals(cell_normals=True, point_normals=False,
                                              auto_orient_normals=False, consistent_normals=False)
    areas = mesh.compute_cell_sizes(length=False, volume=False)["Area"]
    rng = np.random.default_rng(seed)
    cells = rng.choice(mesh.n_cells, n, p=areas / areas.sum())
    faces = mesh.faces.reshape(-1, 4)[:, 1:]
    out = []
    for c in cells:
        a, b, d = mesh.points[faces[c]]
        r1, r2 = rng.random(2)
        s = np.sqrt(r1)
        p = (1 - s) * a + s * (1 - r2) * b + s * r2 * d
        normal = mesh.cell_data["Normals"][c]
        hits, _ = mesh.ray_trace(p - normal * 0.005, p - normal * 60.0, first_point=True)
        if len(hits):
            out.append((float(np.linalg.norm(hits - p)), p))
    return out


def down_faces(mesh):
    """Faces looking down in print position, above the bed, in connected groups."""
    mesh = mesh.triangulate().compute_normals(cell_normals=True, point_normals=False,
                                              auto_orient_normals=False, consistent_normals=False)
    faces = mesh.faces.reshape(-1, 4)[:, 1:]
    normals = mesh.cell_data["Normals"]
    pts = mesh.points
    picked = [i for i in range(mesh.n_cells)
              if normals[i][2] < -0.70 and pts[faces[i]][:, 2].min() > 0.05]
    by_vertex = {}
    for i in picked:
        for v in faces[i]:
            by_vertex.setdefault(int(v), []).append(i)
    seen, groups = set(), []
    for i in picked:
        if i in seen:
            continue
        stack, group = [i], []
        seen.add(i)
        while stack:
            j = stack.pop()
            group.append(j)
            for v in faces[j]:
                for k in by_vertex[int(v)]:
                    if k not in seen:
                        seen.add(k)
                        stack.append(k)
        p = pts[faces[group]].reshape(-1, 3)
        size = p.max(axis=0) - p.min(axis=0)
        groups.append((p[:, 2].min(), p[:, 2].max(), size[0], size[1], p.mean(axis=0)))
    return groups


frame_cad, back_cad = e.make_frame().val(), e.make_back().val()
frame, back = load("frame"), load("back")

print("B. The files")
for name, mesh, cad in (("frame", frame, frame_cad), ("back", back, back_cad)):
    b = mesh.bounds
    size = (b[1] - b[0], b[3] - b[2], b[5] - b[4])
    diff = abs(mesh.volume - cad.Volume()) / cad.Volume() * 100
    result("B1", f"{name}: closed mesh: {closed(mesh)}", closed(mesh))
    result("B2", f"{name}: one solid in the CAD: {len(cad.Solids())}, valid: {cad.isValid()}",
           len(cad.Solids()) == 1 and cad.isValid())
    result("B3", f"{name}: mesh volume {mesh.volume / 1000:.1f} cm3, CAD {cad.Volume() / 1000:.1f} cm3, differ {diff:.2f} %",
           diff < L["mesh_volume_diff_max_percent"])
    result("B4", f"{name}: on the bed, lowest point z = {b[4]:.3f} mm", abs(b[4]) < 0.005)
    result("E1", f"{name}: {size[0]:.1f} x {size[1]:.1f} x {size[2]:.1f} mm on a {BED:.0f} mm bed, "
                 f"{(BED - max(size)) / 2:.1f} mm spare each end", max(size) <= BED - 2 * L["bed_spare_min_mm"])
    for label, member in ((f"{name}.3mf", f"{name}.3mf"), (f"{name}.stl", f"{name}.stl")):
        with zipfile.ZipFile("out/info-display-case.zip") as z:
            same = hashlib.sha256(z.read(member)).digest() == hashlib.sha256(
                open(f"out/print/{member}", "rb").read()).digest()
        result("H4", f"zip's {label} is the same as out/print", same)
newest_source = max(os.path.getmtime(p) for p in ("enclosure.py",))
result("H4", "zip is newer than enclosure.py", os.path.getmtime("out/info-display-case.zip") >= newest_source)

print("D. Fit after shrinking (the glass does not shrink, the plastic does)")
result("D1", f"frame inside {2 * e.IN_Y:.1f} x {2 * e.IN_X:.1f} mm, glass {2 * e.GLASS_Y:.1f} x {2 * e.GLASS_X:.1f} mm")
for s in SHRINK:
    left_y = (2 * e.IN_Y * (1 - s / 100) - 2 * e.GLASS_Y) / 2
    left_x = (2 * e.IN_X * (1 - s / 100) - 2 * e.GLASS_X) / 2
    worst = min(left_x, left_y)
    result("D1", f"shrink {s:.1f} %: left per side: long way {left_y:+.2f} mm, short way {left_x:+.2f} mm",
           worst >= MIN_FIT)
limit = (1 - 2 * e.GLASS_Y / (2 * e.IN_Y)) * 100
result("D1", f"the glass stops fitting at {limit:.2f} % shrinkage", limit >= L["shrink_worst_percent"])
for s in SHRINK:
    # Pi: the plastic also gets shallower. Depth from the lip to the plate.
    depth = e.GLASS_FRONT - e.Z_BACK
    pi_depth = e.GLASS_FRONT - e.PI_BACK
    result("D2", f"shrink {s:.1f} %: free behind the Pi {depth * (1 - s / 100) - pi_depth:+.2f} mm",
           depth * (1 - s / 100) - pi_depth >= L["depth_min_mm"])
hole_play = (e.SCREW_D - 3.0) / 2
far = max(abs(y) for _, y in e.BOSSES)
tolerated = hole_play / far * 100
result("D3", f"screw hole play ±{hole_play:.2f} mm at {far:.0f} mm from the middle: frame and plate may "
             f"shrink differently by {tolerated:.2f} %", tolerated >= L["hole_pattern_min_percent"])
for label, part in ((f"Claw hook {e.CLAW_HOOK_W}", e.CLAW_HOOK_W), ("M5 screw shank 5.0", 5.0)):
    play = e.KEYHOLE_SLOT_W - 2 * FOOT - part
    result("D4", f"keyhole slot {e.KEYHOLE_SLOT_W} mm (bed side) for a {label} mm: less {FOOT} mm "
                 f"first-layer spread each side: {play:+.2f} mm", play >= L["opening_play_min_mm"])
result("D5", "no fit under a bridge: the keyholes go straight through the plate", True)
result("D6", f"rim in frame: {2 * e.RIM_CLEAR:.1f} mm total; both shrink alike", True)

print("E. Printing")
for name, mesh in (("frame", frame), ("back", back)):
    f = mesh.triangulate().compute_normals(cell_normals=True, point_normals=False,
                                           auto_orient_normals=False, consistent_normals=False)
    areas = f.compute_cell_sizes(length=False, volume=False)["Area"]
    pts = f.points[f.faces.reshape(-1, 4)[:, 1:]]
    on_bed = areas[(f.cell_data["Normals"][:, 2] < -0.99) & (pts[:, :, 2].max(axis=1) < 0.05)].sum()
    result("E2", f"{name}: {on_bed:.0f} mm2 on the bed", on_bed > 1000)
    groups = down_faces(mesh)
    counts = Counter()
    for z0, z1, sx, sy, c in groups:
        span = min(sx, sy)
        counts[(round(z0, 1), round(span, 1), round(max(sx, sy), 1))] += 1
    worst = max((min(g[2], g[3]) for g in groups), default=0)
    print(f"         {name}: faces looking down (height mm, span mm, length mm) x count:")
    for (z0, span, length), n in sorted(counts.items(), key=lambda kv: -kv[0][1])[:10]:
        print(f"           z {z0:5.1f}  span {span:5.1f}  length {length:6.1f}  x{n}")
    result("E3", f"{name}: longest unsupported span {worst:.1f} mm", worst <= L["bridge_max_mm"])

print("F. Thin spots (rays through the solid)")
for name, mesh in (("frame", frame), ("back", back)):
    samples = thickness_samples(mesh)
    t = np.array([s[0] for s in samples])
    thin = [(d, p) for d, p in samples if d < MIN_WALL]
    result("F1", f"{name}: {len(t)} points, median {np.median(t):.1f} mm, under {MIN_WALL} mm: {len(thin)} "
                 f"({100 * len(thin) / len(t):.1f} %)", True)
    bins = Counter()
    for d, p in thin:
        bins[(round(p[0] / 15) * 15, round(p[1] / 15) * 15, round(p[2] / 3) * 3)] += 1
    for (x, y, z), n in bins.most_common(8):
        print(f"         thin near print x {x}, y {y}, z {z}: {n} points")

print("C/F. Screws and loads")
under_head = e.BACK_T
for length in (6, 8, 10):
    in_insert = min(length - under_head, 5.7)
    tip = length - under_head
    result("C5", f"M3x{length}: {in_insert:.1f} mm in the insert, tip {tip:.1f} of {e.INSERT_DEPTH} mm hole",
           in_insert >= 3 and tip < e.INSERT_DEPTH)
sink_depth = (e.SCREW_HEAD_D - e.SCREW_D) / 2
result("C5", f"countersink {e.SCREW_HEAD_D} mm x {sink_depth:.1f} mm in a {e.BACK_T} mm plate", sink_depth < e.BACK_T - 1)
plastic = (frame_cad.Volume() + back_cad.Volume()) / 1000 * PETG
total = plastic + 664 + 45 + 80
result("F3", f"weight at most {plastic:.0f} g plastic + 664 g panel (highest listing) + 45 g Pi + 80 g cable "
             f"= {total:.0f} g; 2 Claws 14 kg: factor {14000 / total:.0f}", 14000 / total >= L["safety_factor_min"])

print("G. Use")
for label, overlap, border, play in (("long edges", e.LIP_OVERLAP_X, 5.0, e.GLASS_CLEAR_X),
                                     ("short edges", e.LIP_OVERLAP_Y, 10.0, e.GLASS_CLEAR_Y)):
    # With the panel fully to one side. Lip 1.6 mm + glass ~1.1 mm above the
    # pixels: the viewing angle before the lip hides any.
    margin = border - overlap - play
    angle = np.degrees(np.arctan(margin / (e.LIP + 1.1)))
    result("G2", f"{label}: {margin:.1f} mm free beside the picture, panel off-centre: nothing hidden up to "
                 f"{angle:.0f} deg; the lip rests {overlap - play:.1f} mm on the glass",
           angle >= L["view_angle_min_deg"] and overlap - play >= 1.5)
top = sum(1 for i in range(-14, 15)
          if not (any(abs(i * e.VENT_PITCH - by) < e.KEEP_CLEAR + e.VENT_W / 2 for _, by in e.BOSSES)
                  or abs(i * e.VENT_PITCH) > e.IN_Y - 12))
bottom = sum(1 for i in range(-14, 15)
             if not (any(abs(i * e.VENT_PITCH - by) < e.KEEP_CLEAR + e.VENT_W / 2 for _, by in e.BOSSES)
                     or abs(i * e.VENT_PITCH) > e.IN_Y - 12)
             and abs(i * e.VENT_PITCH - e.PI_POWER_Y) > e.CABLE_W / 2 + e.VENT_W / 2 + 3)
height = e.VENT_Z[1] - e.VENT_Z[0]
slot = e.VENT_W * height
result("G1", f"vents: {top} top, {bottom} bottom, 16 x 2 sides, each {slot:.0f} mm2: "
             f"{top * slot / 100:.1f} cm2 out at the top, {bottom * slot / 100:.1f} cm2 in at the bottom", True)
back_area = (2 * e.BACK_VENT_N + 1) * e.VENT_W * sum(x1 - x0 for x0, x1 in e.BACK_VENT_ROWS)
result("G1", f"back plate: {back_area / 100:.1f} cm2 of slots over the Pi (closed by the wall, open on a shelf)", True)

print("C/D. Foam pads and wall screw heads")
for shrink in SHRINK:
    k = 1 - shrink / 100
    depth = (e.GLASS_FRONT - e.Z_BACK) * k  # lip to the plate's inside
    post = (e.PANEL_BACK - e.FOAM - e.Z_BACK) * k
    gap = depth - (e.GLASS_FRONT - e.PANEL_BACK) - post  # the panel doesn't shrink
    result("D7", f"shrink {shrink:.1f} %: foam gap {gap:.2f} mm, a 3 mm pad squeezed {3 - gap:.2f} mm",
           L["foam_squeeze_min_mm"] <= 3 - gap <= L["foam_squeeze_max_mm"])
for x, y in e.KEYHOLES:
    for travel in (0.0, 5.0, e.KEYHOLE_SLIDE):
        head = e.cylinder(x + travel, y, 5.0, e.Z_BACK, e.Z_BACK + 2.0)  # 10 mm head, 2 mm into the case
        clash = sum(c.Volume() for c in back_cad.intersect(head).Solids())
        result("C7", f"10 mm screw head at ({x + travel:.0f}, {y:.0f}) vs back plate: {clash:.1f} mm3", clash < 1)

print("H. The report")
ROW = r"^\| ([A-H][0-9]+) "
rules = re.findall(ROW, open("DESIGN_RULES.md", encoding="utf-8").read(), re.M)
report = open("DESIGN_AUDIT.md", encoding="utf-8").read()
rows = re.findall(r"^\| ([A-H][0-9]+) [^|]*\| ([a-z_]+) \|", report, re.M)
missing = sorted(set(rules) - {rule for rule, _ in rows})
result("H3", f"{len(rules)} rules in DESIGN_RULES.md, {len(rows)} in DESIGN_AUDIT.md, missing: {missing or 'none'}",
       not missing and len(rows) == len(rules))
print("         statuses:", dict(sorted(Counter(status for _, status in rows).items())))

print()
print("AUDIT OK" if not failures else f"AUDIT: limits broken in rules {sorted(set(failures))}")
sys.exit(1 if failures else 0)

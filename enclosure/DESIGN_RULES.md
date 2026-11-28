---
title: Design rules for AI-assisted 3D modelling
version: 1.2
applies_to: FDM 3D printing, 0.4 mm nozzle
rule_id_format: letter + number, e.g. D1
statuses: pass, fail, partly, not_verified, declined
limits:
  shrink_worst_percent: 0.8
  fit_min_per_side_mm: 0.2
  depth_min_mm: 1.0
  hole_pattern_min_percent: 0.25
  first_layer_spread_mm: 0.2
  opening_play_min_mm: 0.2
  bridge_sag_room_min_mm: 0.3
  foam_squeeze_min_mm: 0.3
  foam_squeeze_max_mm: 1.8
  bed_spare_min_mm: 3.0
  bridge_max_mm: 30.0
  wall_min_mm: 1.2
  insert_wall_min_mm: 1.5
  safety_factor_min: 4.0
  view_angle_min_deg: 30.0
  mesh_volume_diff_max_percent: 1.0
---

# Design rules for AI-assisted 3D modelling

Rules for an AI (or a person) that designs a part for FDM 3D printing, written
so that the first print works. They apply to any project and any CAD tool.

**The main rule: a check that wasn't run is not a pass.** Every rule below
names its evidence. If the evidence is missing, report the rule as *not
verified*. Don't call a design ready because it looks right or its final
position has no overlaps.

## How to use this file

**People:** read the tables. Each rule says what to require and what proves it.

**AI tools:** the block at the top is YAML, and programs can read `limits` from
it. Rule IDs are stable, so cite them. When you check a design:

1. Check every rule, in order, and give each one a status from `statuses`.
2. Give the measured number, or say why you couldn't measure it. Use
   `not_verified` if you didn't run a check.
3. Don't change a limit to make a design pass. If a project needs a different
   limit, record the reason in its report.
4. After any design change, rebuild the files and check again.
5. Report every failure, and let the person decide on trade-offs and spending.

Limits are starting values for a 0.4 mm nozzle.

## A. Facts

| Rule | Requirement | Evidence |
|---|---|---|
| A1 | Measure every dimension the fit depends on on the real part. Vendor models can be wrong or a different revision. | Caliper table: model value next to measured value |
| A2 | Label each input: *measured*, *vendor*, *published* or *assumed*. | Comment or table beside the number |
| A3 | Never present an assumption as fact, in code comments, documents or replies. | Search documents for claims without a source |
| A4 | Fix the exact bought parts (insert, screw, foam) before printing. A different part can invalidate a printed hole. | Parts list with sizes and each part's source |
| A5 | State the units, the axes and which way is up in real use. | File header |

## B. Files

| Rule | Requirement | Evidence |
|---|---|---|
| B1 | The mesh is closed: every edge belongs to exactly two faces. | Edge count on the exported file |
| B2 | Each printed part is one valid solid. | CAD validity check |
| B3 | The exported mesh matches the CAD. | Volumes within 1 % |
| B4 | The part lies exactly on the bed, in print orientation. | Lowest point z = 0 |
| B5 | The file opens and slices in the slicer actually used. | Slicer preview, by a person if the AI can't run it |

## C. Assembly

| Rule | Requirement | Evidence |
|---|---|---|
| C1 | Check the **path** of every part into place, not only its final position. | Swept-volume collision check for each step |
| C2 | Hands and tools can reach every step (iron, screwdriver, fingers). | Tool shape checked against the parts |
| C3 | The written assembly order is the order that was checked. | Instructions compared with the check |
| C4 | Parts that need service can be reached again without damage. | Disassembly steps written and checked |
| C5 | Add up every fastener: thread engaged, tip clear of the hole's end, head seated. | Calculation for each allowed length |
| C6 | Every cable has a path, with its plug and bend radius, during and after assembly. | Plug and cable shapes in the collision check |
| C7 | Check mounting to the building, including the movement used to hang it. Model the **whole** hanger that stands out of the wall (hook, screw head), not just its flat part, and move the case as a person can: held flat against the wall, then slid. Anything that needs the case tilted fails. | Collision check of the full hanger along the movement; the check must fail on a known-bad design |

## D. Tolerances

| Rule | Requirement | Evidence |
|---|---|---|
| D1 | **Clearance around a part that doesn't shrink is proportional to length.** Check the longest dimension at the material's worst published shrinkage. A fixed "0.5 mm" is not enough on a long part. | Remaining gap ≥ 0.2 mm per side at worst shrinkage |
| D2 | Check depth stacks at worst shrinkage too. | Gap ≥ 1 mm behind the deepest part |
| D3 | Screw patterns on separate parts must survive different shrinkage between the parts. | Hole play covers ≥ 0.25 % over the longest distance |
| D4 | Openings on the bed side close up from first-layer spread (about 0.2 mm per side). | Play ≥ 0.2 mm after subtracting it |
| D5 | Bridges sag. A fit under a bridge needs room for that. | ≥ 0.3 mm spare under the bridge |
| D6 | Mating printed parts have a stated gap, and they shrink about alike only if printed alike. | Gap stated, same material and printer |
| D7 | A compliant part (foam, spring) must work across the whole tolerance range. | Squeeze within its range at every shrinkage |

## E. Printing

| Rule | Requirement | Evidence |
|---|---|---|
| E1 | The part fits the real bed with ≥ 3 mm spare at each edge, and start-up purge lines stay clear. | Size against bed; slicer preview for the purge lines |
| E2 | The first layer has enough contact area. | Area on the bed |
| E3 | No unsupported face beyond 45° unless it's a bridge. Bridges ≤ 30 mm. Nothing floats. | Down-facing faces listed with their spans |
| E4 | The file is already in its print orientation, and the instructions say so. | Exported position; notes |
| E5 | The material suits the printer and the use (enclosure, temperature, heat from inside). | Printer, material and temperature compared |

## F. Strength

| Rule | Requirement | Evidence |
|---|---|---|
| F1 | Walls are ≥ 1.2 mm (3 lines) wherever they matter. | Thickness sampled across the surface |
| F2 | Main loads don't try to split layers apart. | Load direction compared with print direction |
| F3 | Hanging and load-bearing parts have a safety factor ≥ 4 on total weight. | Weight sum using the highest figure found |
| F4 | ≥ 1.5 mm of plastic all round a heat-set insert, for its full depth. | Ring-of-material check |

## G. Use

| Rule | Requirement | Evidence |
|---|---|---|
| G1 | Heat has a way out, with an inlet low and an outlet high. Prove it by measuring the finished product. | Vent area now; temperature under load after assembly |
| G2 | Nothing hides the screen, at normal viewing angles and with the part's play. | Angle calculation ≥ 30° |
| G3 | A pull on a cable reaches the case, not a connector on a circuit board. | Strain relief named in the design |
| G4 | Controls and connectors the user needs stay reachable. | List compared with the design |

## H. Process

| Rule | Requirement | Evidence |
|---|---|---|
| H1 | Re-run all checks after every change. | Checks exit with an error on failure |
| H2 | Passing at nominal size proves nothing about tolerances. Check both. | Separate tolerance check |
| H3 | Reports show measured numbers, rule by rule, including failures. | Audit report |
| H4 | The files sent out are built from the checked design. | File comparison and timestamps |
| H5 | Documents match the current design. | Read them against the design after each change |
| H6 | The person decides on trade-offs and on spending money. Give options with costs. | Decisions recorded |
| H7 | Where a costly print depends on something unverified, offer a cheap test piece. | Offered; decision recorded |
| H8 | Write down what to inspect on the first print, before relying on it. | First-print checklist |

## Sources for the published numbers

- PETG shrinkage 0.3–0.8 %: [Bambu Lab forum](https://forum.bambulab.com/t/whats-your-preferred-method-for-measuring-percent-shrinkage/72940?page=3). 0.2–1.0 % also appears in [Filament2Print](https://filament2print.com/en/blog/contrazioni-warping-stampa-3d).
- About 0.5 % measured on a Bambu Lab A1: [MakerWorld dimensional test](https://makerworld.com/en/models/1090467-dimensional-accuracy-test).
- 4.0 mm hole for most M3 brass heat-set inserts: [Accu chart](https://accu-components.com/p/488-threaded-insert-hole-size-charts-for-3d-printing-pla-petg-resin).

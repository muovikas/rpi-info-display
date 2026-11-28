# Design audit: wall case

Checked against [DESIGN_RULES.md](DESIGN_RULES.md) (version 1.2) on 7 November
2026, after the first print and the fixes listed below. The numbers come from `tools/design_audit.py` and
`check_fit.py` unless the row says otherwise. Re-run both after any change.

**Verdict: every measurable limit passes.** No rule has the status `fail`. The
`partly` and `not_verified` rows can only be closed with the real parts, slicer
or finished case, so they are the first-print checks below. They are risks to
accept, not known faults.

## Result by rule

| Rule | Status | Evidence |
|---|---|---|
| A1 Measure real parts | partly | Glass, border and plugs measured. Pi depth measured at 32.6 mm (2.12 mm spare at worst). **3M Claw not measured**; its hook's shape comes from the template. It hangs in the keyholes on the first case |
| A2 Label inputs | partly | Measurements are labelled in the README and the main ones in the code, but not every number |
| A3 No assumptions as facts | pass | Clearance claim replaced; insert hole now says "not confirmed for Mintion" |
| A4 Exact bought parts | partly | Insert, screws, foam and cable clip specified; hole size is the common 4.0 mm, not Mintion's own figure |
| A5 Units, axes, up | pass | File header |
| B1 Closed mesh | pass | Both parts |
| B2 One valid solid | pass | Both parts |
| B3 Mesh matches CAD | pass | 124.8 and 128.3 cm³, 0.00 % difference |
| B4 On the bed | pass | z = 0.000 mm for both parts |
| B5 Opens and slices | partly | An earlier 3MF opened in Bambu Studio (geometry only). Slicing not yet confirmed |
| C1 Path of every part | pass | `check_fit.py`, at nominal size; rule D1 covers shrinkage |
| C2 Tool access | pass | Soldering iron and screws |
| C3 Written order | pass | README now includes the cable clip and the insert depth |
| C4 Service | pass | By reasoning: remove 6 screws and the back plate to reach the Pi. Not simulated |
| C5 Fasteners | pass | M3×6: 3.0 mm in the insert; M3×8: 5.0; M3×10: 5.7, tip 7 of the 9 mm hole |
| C6 Cable path | pass | Micro-USB plug and cable. The optional USB-C isn't modelled |
| C7 Hanging | pass | Keyholes clear for a 10 mm head. The Claw's whole hook goes in with the case flat against the wall and slides 8.0–8.5 mm, its tip 2.0 mm over the slot's end; the same check fails on the old Claw pockets. Claws in the keyholes hold the first case |
| D1 Shrinkage fit | pass | +0.23 mm long way, +0.20 mm short way at 0.8 %. Stops fitting at 0.99 % |
| D2 Depth | pass | 2.12 mm behind the Pi at 0.8 % |
| D3 Screw pattern | pass | Hole play ±0.30 mm covers 0.26 % |
| D4 Bed-side openings | pass | Keyhole slot 6.0 mm: +1.60 mm for the Claw's hook, +0.60 mm for an M5 shank |
| D5 Sag under bridges | pass | No fit under a bridge since the Claw pockets were removed |
| D6 Mating parts | pass | Rim gap 1.0 mm in total, if both parts are printed alike |
| D7 Foam pads | pass | Squeezed 1.00–1.05 mm at every shrinkage. Print errors can add to this |
| E1 Bed size | partly | 4.7 mm spare at each end. **A1 purge lines to be checked in the preview** |
| E2 First layer | pass | 7278 and 39686 mm². The first frame, printed without a brim, bent at the corners: the notes now ask for a 3–4 mm brim |
| E3 Overhangs and bridges | pass | Frame: 3 mm bridges. Back plate: 5.7 mm at most |
| E4 Print orientation | pass | In the files and the notes |
| E5 Material | pass | PETG; the A1 is open, so no ASA |
| F1 Walls | pass | No sample under 1.2 mm on either part |
| F2 Layer direction | pass | By reasoning: the wedge's load runs along the layers. Screws pull across layers, under a small load |
| F3 Safety factor | pass | At most 1110 g; 2 Claws 14 kg, factor 13. Panel weight is the highest listing found (664 g) |
| F4 Plastic around inserts | pass | 1.5 mm all round, full depth, all 6 |
| G1 Heat | pass | Vents 18.6 cm² out at the top, 16.6 cm² in at the bottom; 21.1 cm² of slots in the back plate (closed on a wall, so the measurements below still hold there; a shelf with a Pi 4 and fan is not measured). Closed case, 6 Nov 2026: normal use 53 °C; 15 min at full load 83 °C, clock capped at 926–980 MHz (open air: 82 °C, 1.0 GHz); back to 55 °C 10 min later |
| G2 Screen visibility | pass | With the panel fully to one side: clear to 32° and 34°. The lip rests at least 1.7 mm on the glass |
| G3 Cable strain relief | pass | Adhesive clip on the back plate. Not tested |
| G4 Reachable controls | pass | The panel turns on by itself after a power cut. SD card needs the back plate off |
| H1 Re-run checks | pass | Both scripts exit with an error on failure |
| H2 Nominal isn't enough | pass | `check_fit.py` covers nominal, the audit covers shrinkage |
| H3 Report with numbers | pass | This file; the audit fails if a rule is missing from it |
| H4 Files match the design | pass | Zip matches out/print and is newer than the code |
| H5 Documents current | pass | README, print notes and code comments updated. The shared page still has the version without back slots |
| H6 Person decides | pass | Hanging, screw count and test piece were decided by the owner |
| H7 Test piece | declined | Offered for the Claw pocket; the owner chose the full part. The pocket then failed, and the keyholes were the fallback |
| H8 First-print checks | pass | Below |

## What changed after the first audit

The first audit, before these fixes, found the glass would stop fitting at
0.42 % shrinkage.

| Rule | Change |
|---|---|
| D1 | Glass clearance 0.5 mm → 1.2 mm long way, 0.8 mm short way. Outer size now 246.7 × 162.8 mm |
| G2 | Lip over the glass: long edges 4 → 2.5 mm, short edges 8 → 7 mm |
| D3 | Back plate screw holes 3.4 → 3.6 mm |
| D4 | Exact Claw pocket and hook slot 0.5 mm wider each side |
| D5 | Claw pocket depth 1.1 → 1.5 mm. The wedge doesn't change, because it starts at 1.5 mm |
| B4 | Parts placed by their mesh, not the CAD bounding box |
| G3 | Adhesive cable clip added to the parts list and the assembly steps |

## What changed after the first print

| Rule | Change |
|---|---|
| C7 | The Claw pockets were removed: the hook could only get in with the case tilted, because the check modelled the Claw's flat plate and not its hook. The Claws hang in the keyholes, and `check_fit.py` now moves the whole hook in flat and slides it |
| D4 | Keyhole slot 5.5 → 6.0 mm: an M5 shank had only 0.1 mm of play after first-layer spread |
| E2 | Print notes: 3–4 mm brim and 30–50 % part cooling for the frame; the first one bent at the corners |
| G1 | 9 Nov 2026: 13 vent slots in the back plate over the Pi, and a cable notch at its bottom edge, for shelf use. Only the back plate changes. `check_fit.py` checks the cable bending out backwards |

## First-print checklist (H8)

1. In the slicer preview, the purge lines clear the part and the size reads about 246.7 × 162.8 mm.
2. The frame prints with a 3–4 mm brim, and lies flat on a table once removed.
3. Before assembly, measure the frame's inside length: at least 240.0 mm is needed for the glass, which measures 239.5 mm.
4. Check that your inserts suit a 4.0 mm hole, then press each one about 0.2 mm below the surface.
5. Hang the case on the Claws in the keyholes (or on the screws) and check that it hangs flat against the wall.
6. Done on the first case (G1): no need to repeat unless the vents change.

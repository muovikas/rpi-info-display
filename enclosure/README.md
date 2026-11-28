# Wall case

A 3D-printed wall case for the Waveshare 10.1DP-CAPLCD with the Raspberry Pi
on its back. Designed in code with [CadQuery](https://cadquery.readthedocs.io)
(Python): `enclosure.py` builds the parts from the measurements at its top,
so a change is one number and a re-run.

| Part | What it is | Print |
|---|---|---|
| `frame` | front lip over the glass edge, walls with vent slots (top, sides, bottom), cable slot (bottom); the 7 mm top and bottom walls hold the heat-set inserts | face down (lip on the bed), no supports |
| `back` | plate against the wall: vent slots over the Pi, a notch for the cables, two keyholes (wall screws or 3M Claws), posts that press the panel forward, rim, countersunk screw holes | wall side down, no supports |
| `test_frame_corner`, `test_back_corner` | one corner of each, to test the fit first | as above |

`enclosure.py` also writes **`out/info-display-case.zip`** for the print
service: the frame and the back plate already turned the way they print
(STL and STEP) and `PRINT-NOTES.txt` with the settings below. The test
corners are left out, so a service doesn't print (and charge for) them.

Outer size about 247 × 163 × 37 mm (needs a 256 mm print bed or bigger).

`check_fit.py` walks through the assembly: each step's path (the panel and
the back plate pushed in from behind) and final position, the plastic
around the insert holes, the foam gap at each post, the screws, and hanging
on two 3M Claws (the whole hook pushed in with the case flat). Run it
after every change; it exits with an error if any step fails.

## Setup (once)

```powershell
cd enclosure
python -m venv .venv
.venv\Scripts\python -m pip install -r requirements.txt
```

Vendor models (not in git) go to `enclosure/models/`:

- `10_1DP-CAPLCD.stp` from Waveshare's `10_1DP-CAPLCD_3D.zip`
- `raspberry_pi_3_b_plus.stp` from `raspberry-pi-3-b-1.snapshot.8.zip`, then
  `.venv\Scripts\python tools\place_pi.py` (puts the Pi on the panel's
  standoffs and saves a quick-loading simplified copy)

## Workflow

```powershell
.venv\Scripts\python enclosure.py     # -> out\*.stl (for the slicer), out\*.step
.venv\Scripts\python check_fit.py     # the assembly, step by step, at exact size
.venv\Scripts\python tools\design_audit.py  # DESIGN_RULES.md: files, shrinkage, printing
.venv\Scripts\python tools\validate.py    # valid, one piece, no tilted faces
.venv\Scripts\python tools\render3d.py    # 3D pictures -> out\3d_*.png
.venv\Scripts\python tools\views.py       # exact side cuts -> out\view_section_*.png
```

`tools/` also has `inspect_step.py`, `find_holes.py`, `probe.py` and
`depthmap.py`, used to measure the vendor models.

## What the models told us

- Panel glass 239 × 147 mm, 13.7 mm deep including the driver board.
- The back has two sets of M2.5 standoffs: **49 × 58 mm for the Pi** and
  65 × 100 mm (around the driver board). The back plate has 4 mm holes at
  70 × 106 mm.
- On the standoffs the Pi's HDMI lines up with the panel's HDMI (for
  Waveshare's adapter); the Pi's power connector and the panel's touch USB
  face the same edge, which is the **bottom** of the case.
- Deepest part: the Pi's USB/Ethernet ports, 29.3 mm behind the glass front
  in the model, 32.6 mm measured (the case uses 32.6).
- The model is a Pi 3B+; the 3B has the same board, holes and connectors.

## Before ordering a print

Fits allow for PETG shrinking up to 0.8 % (rule D1 in `DESIGN_RULES.md`), and the
3 mm foam pads are squeezed about 1 mm (a 2.0 mm gap). The design comes from the
vendor models; check these on the real parts with a caliper first:

| Measure | Model says | Measured | Set in `enclosure.py` |
|---|---|---|---|
| Glass width × height | 239.0 × 147.0 mm | 239.5 × 147.2 mm | `GLASS_Y`, `GLASS_X` (half of each) |
| Glass overhang past the LCD module | 2.0 / 8.0 / 2.4 mm | 1.9–2.2 / 8 / 2.5 mm | (matches) |
| Glass edge to where the picture starts | – | 5 mm long edges, 10 mm short | `LIP_OVERLAP_X` 2.5, `LIP_OVERLAP_Y` 7 |
| Glass front to the Pi's highest point | 29.3 mm | 32.6 mm | `PI_BACK` |
| Pi and panel power cables | – | plugs 10.3 × 6.7 (micro-USB), 11.2 × 6.2 (USB-C), one behind the other; cables bend within ~45 mm of the Pi | `CABLE_W`, `CABLE_TOP` |
| Wall screws | – | up to M5 | `KEYHOLE_*` |
| Heat-set inserts: Mintion M3 × 5.7 × 4.6 mm | 4.0 mm hole | 4.0 mm hole (the common M3 size; not confirmed for Mintion), in 7 mm thick top and bottom walls | `INSERT_D`, `WALL_X` |

For an FDM service: frame face down, back plate wall side down, no supports.
For SLS/MJF (nylon): orientation and supports don't matter.

## Shopping list

- 6 × M3 heat-set inserts, M3 × 5.7 mm × 4.6 mm (e.g. Mintion), for a 4.0 mm hole
- 6 × M3 countersunk screws, 6–10 mm long: hex (DIN 7991) or Phillips (DIN 965,
  e.g. PH1). M3×8 is ideal; M3×6 grips 3 mm of the insert, M3×10 fits too.
- 6 × self-adhesive soft foam pads (closed-cell EVA, neoprene or PE foam),
  3 mm thick, about 10 mm across. Not felt or hard rubber bumpers: they
  don't squeeze enough to take up the print tolerances.
- 1 × self-adhesive cable clip, for the power cable inside the case
- 2 × wall screws with plasterboard anchors: shank 4–5 mm (up to M5), head
  8–10 mm, left ~5 mm out of the wall. Place them 160 mm apart, level.

## Print settings

PETG (or ASA) rather than PLA: the Pi runs at ~60 °C, where PLA softens.
0.2 mm layers, 3–4 walls, 15–20 % infill, no supports, no brim. Bed at least
256 × 256 mm (one part per plate).

## On a shelf

The back plate's slots (21 cm²) are closed on a wall and open on a shelf, where
they let a Pi 4's fan draw air straight in. A heatsink and fan can be at most
16–19 mm tall (`tools/try_pi4.py`). The cables bend inside the case and leave
backwards through the notch at the bottom of the back plate.

Don't stand it upright on rubber feet alone: the base is only about 35 mm deep,
and a push of about 1.2–1.4 N (120–140 g) high on the screen tips it over
backwards. A shelf needs a stand that leans it back. Not tested yet: a Pi 4
with a fan on a shelf needs its own heat run.

## Assembly

1. Press the inserts into the holes in the frame's back edge (top and bottom
   walls) with a soldering iron, about 0.2 mm below the surface so the back
   plate lies flat.
2. Pi on the panel's inner standoffs, HDMI and USB adapters connected.
3. Panel face down into the frame, foam pads on the back plate's posts. Try
   it without pads first: the first case was snug without them.
4. Power cable straight out through the bottom slot, held by the cable clip on
   the back plate near the slot, so a pull can't reach the Pi's connector. Back
   plate on, 6 screws.
   The Pi's official supply also powers the panel (through the touch USB):
   no under-voltage at full CPU load and 100 % brightness, so the panel's own
   supply is not needed. The slot fits both cables if you use it anyway.
5. Hang it, either way:
   Both ways use the same two keyholes, 160 mm apart. Mark the wall through
   them with the back plate held level: closer than measuring, as there is
   only ±0.8 mm of play sideways.
   - **Wall screws:** heads into the round holes, slide down.
   - **Two 3M Claws (7 kg each, for plasterboard):** press them in at the
     marks, level, top edges about 34 mm below where the case's top will be.
     Hold the case flat against the wall about 8 mm too high, with the hooks
     in the round holes, then slide it down.

If the picture is upside down after assembly, change `SCREEN_ROTATION` in the
Pi's `info-display.env` between `normal` and `180`; kiosk.sh applies it when
Chromium restarts (`pkill -x chromium`), and touch follows. The first case
was assembled so that the boot screen is the right way up: `normal`.

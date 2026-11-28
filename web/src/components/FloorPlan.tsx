import { Fragment, type ReactNode } from 'react'
import type { RoomReading } from '../api/types.ts'
import { formatNumber } from '../lib/format.ts'
import {
  HOUSE,
  PLAN_HEIGHT,
  PLAN_WIDTH,
  ROOMS,
  TERRACES,
  rotate,
  temperatureLevel,
  type Box,
  type Room,
} from '../lib/floorplan.ts'

// Rooms narrower than this (in plan units) get a compact label.
const SMALL_ROOM = 70
// Above this the heater is really heating; below, the plug is on but the
// heater's own thermostat keeps it idle (a plug itself draws ~1 W).
const HEATING_MIN_WATTS = 5

type Props = {
  readings: Map<string, RoomReading>
}

// The floor plan as SVG: terraces, rooms and their readings.
// SVG units are the source image's pixels; the SVG scales to fit the screen.
export function FloorPlan({ readings }: Props) {
  const house = rotate(HOUSE)
  return (
    <svg
      className="floorplan"
      viewBox={`0 0 ${PLAN_WIDTH} ${PLAN_HEIGHT}`}
      aria-label="Pohjapiirros"
    >
      {TERRACES.map((t, i) => (
        <rect key={i} className="plan-terrace" {...rotate(t)} />
      ))}
      {ROOMS.filter((room) => !room.outdoor).map((room) => (
        <rect key={room.id} className="plan-room" {...rotate(room.rect)} />
      ))}
      <rect className="plan-wall" {...house} />
      {ROOMS.filter((room) => room.detached).map((room) => (
        <rect
          key={`wall-${room.id}`}
          className="plan-wall"
          {...rotate(room.rect)}
        />
      ))}
      {ROOMS.map((room) => (
        <RoomLabel
          key={room.id}
          room={room}
          box={rotate(room.rect)}
          reading={readings.get(room.id)}
        />
      ))}
    </svg>
  )
}

// One line of a room's label: its height (plan units) and how to draw it
// with its baseline at y.
type Line = { key: string; height: number; draw: (y: number) => ReactNode }

function RoomLabel({
  room,
  box,
  reading,
}: {
  room: Room
  box: Box
  reading: RoomReading | undefined
}) {
  const cx = box.x + box.width / 2
  const cy = box.y + box.height / 2
  const small = Math.min(box.width, box.height) < SMALL_ROOM
  const t = reading?.temperature ?? null
  const h = reading?.humidity ?? null
  const heater = reading?.heater ?? null
  // A sensor that is set up but silent (dead battery…) is shown as a fault,
  // like "#BAD" on an industrial display, not just left out.
  const noConnection = reading?.noConnection ?? []
  const tFault = noConnection.includes('temperature')
  const hFault = noConnection.includes('humidity')
  const heaterFault = noConnection.includes('heater')
  // Comfort colors only make sense for heated indoor rooms, not for the
  // yard or the unheated shed.
  const level =
    t === null || room.outdoor || room.detached ? 'ok' : temperatureLevel(t)

  const text = (className: string, content: string) => (y: number) => (
    <text className={className} x={cx} y={y} textAnchor="middle">
      {content}
    </text>
  )

  // The lines shown, top to bottom. They are stacked and centered in the
  // room, so the label fits whatever combination of values the room has.
  const lines: Line[] = [
    {
      key: 'name',
      height: small ? 16 : 18,
      draw: text(
        t === null && h === null && !tFault && !hFault
          ? 'plan-name only'
          : 'plan-name',
        room.name,
      ),
    },
  ]
  if (t !== null || tFault) {
    lines.push({
      key: 'temp',
      height: small ? 22 : 34,
      draw: text(
        `plan-temp ${t === null ? 'fault' : level}${small ? ' small' : ''}`,
        t === null ? '––,–°' : `${formatNumber(t, 1)}°`,
      ),
    })
  }
  if (h !== null || hFault) {
    lines.push({
      key: 'humidity',
      height: 18,
      draw: text(
        h === null ? 'plan-humidity fault' : 'plan-humidity',
        h === null ? '–– %' : `${formatNumber(h)} %`,
      ),
    })
  }
  if (heater?.on || heaterFault) {
    lines.push({
      key: 'heater',
      height: 24,
      draw: (y) => (
        <HeaterLine
          x={cx}
          y={y}
          power={heater?.power ?? null}
          fault={heaterFault}
        />
      ),
    })
  }
  if (tFault || hFault) {
    lines.push({
      key: 'fault',
      height: 15,
      draw: text('plan-fault', 'EI YHTEYTTÄ'),
    })
  }

  const total = lines.reduce((sum, line) => sum + line.height, 0)
  let top = cy - total / 2
  return (
    <g>
      {lines.map((line) => {
        const baseline = top + line.height * 0.8
        top += line.height
        return <Fragment key={line.key}>{line.draw(baseline)}</Fragment>
      })}
    </g>
  )
}

// Heater plug on: heat-wave symbol and its power ("845 W"), orange while
// it really heats, grey while its own thermostat keeps it idle ("0 W").
// Plug not answering: amber with "–– W".
function HeaterLine({
  x,
  y,
  power,
  fault,
}: {
  x: number
  y: number
  power: number | null
  fault: boolean
}) {
  let label = 'päällä' // on (power not measured)
  if (fault) label = '–– W'
  else if (power !== null) label = `${formatNumber(power)} W`
  let state = 'heating'
  if (fault) state = 'fault'
  else if (power !== null && power <= HEATING_MIN_WATTS) state = 'idle'
  return (
    <g className={`plan-heater ${state}`}>
      {/* Three wavy lines rising: the usual "heat" symbol. */}
      <g transform={`translate(${x - 34} ${y - 15})`}>
        {[0, 6, 12].map((dx) => (
          <path
            key={dx}
            d={`M${dx + 2} 17 c-3 -3 3 -5 0 -8 c-3 -3 3 -5 0 -8`}
            className="plan-heater-icon"
          />
        ))}
      </g>
      <text className="plan-heater-text" x={x - 12} y={y}>
        {label}
      </text>
    </g>
  )
}

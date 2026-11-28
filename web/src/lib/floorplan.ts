// An example floor plan (a made-up house): replace the rooms with your own.
// Coordinates are pixels in a portrait drawing of the home (e.g. traced
// from an estate agent's floor plan image), along the middle of the walls.
// The display shows it rotated 90° clockwise to fill the landscape screen.

export type Rect = { x1: number; y1: number; x2: number; y2: number }

export type Room = {
  id: string // matches the room ids in the backend's rooms.json
  name: string
  rect: Rect
  detached?: boolean // a separate building, drawn with its own walls
  outdoor?: boolean // not a room: only the label is drawn, in the open
}

export const ROOMS: Room[] = [
  {
    id: 'olohuone',
    name: 'Olohuone',
    rect: { x1: 780, y1: 360, x2: 1000, y2: 560 },
  },
  {
    id: 'keittio',
    name: 'Keittiö',
    rect: { x1: 1000, y1: 360, x2: 1140, y2: 560 },
  },
  {
    id: 'makuuhuone',
    name: 'Makuuhuone',
    rect: { x1: 780, y1: 560, x2: 920, y2: 740 },
  },
  {
    id: 'kylpyhuone',
    name: 'Kylpyhuone',
    rect: { x1: 920, y1: 560, x2: 1010, y2: 650 },
  },
  { id: 'sauna', name: 'Sauna', rect: { x1: 920, y1: 650, x2: 1010, y2: 740 } },
  {
    id: 'eteinen',
    name: 'Eteinen',
    rect: { x1: 1010, y1: 560, x2: 1140, y2: 740 },
  },
  {
    id: 'tyohuone',
    name: 'Työhuone',
    rect: { x1: 780, y1: 740, x2: 1040, y2: 860 },
  },
  { id: 'wc', name: 'WC', rect: { x1: 1040, y1: 740, x2: 1140, y2: 860 } },
  {
    // A separate storage shed in the yard.
    id: 'varasto',
    name: 'Varasto',
    rect: { x1: 1040, y1: 900, x2: 1150, y2: 1015 },
    detached: true,
  },
  {
    // The outdoor sensor: only its label is drawn, in the yard.
    id: 'ulkona',
    name: 'Ulkona',
    rect: { x1: 965, y1: 880, x2: 1035, y2: 1015 },
    outdoor: true,
  },
]

// Outer walls of the house and the two terraces (outlines only).
export const HOUSE: Rect = { x1: 780, y1: 360, x2: 1140, y2: 860 }
export const TERRACES: Rect[] = [
  // Terrace by the living room and the kitchen.
  { x1: 780, y1: 200, x2: 1140, y2: 360 },
  // A smaller one by the study.
  { x1: 780, y1: 860, x2: 950, y2: 960 },
]

// The traced area in the image: house, terraces, the shed and the yard.
const AREA = { left: 764, right: 1156, top: 181, bottom: 1022 }

/** Size of the rotated plan, in image pixels. */
export const PLAN_WIDTH = AREA.bottom - AREA.top
export const PLAN_HEIGHT = AREA.right - AREA.left

export type Box = { x: number; y: number; width: number; height: number }

/**
 * Turns a rectangle in the (portrait) image into the rotated (landscape)
 * plan: 90° clockwise, so the image's top edge becomes the plan's right edge.
 */
export function rotate(r: Rect): Box {
  return {
    x: AREA.bottom - r.y2,
    y: r.x1 - AREA.left,
    width: r.y2 - r.y1,
    height: r.x2 - r.x1,
  }
}

export type TemperatureLevel = 'cold' | 'ok' | 'warm'

// Comfortable indoor range, °C. Outside it the reading is colored.
export const COLD_BELOW = 19
export const WARM_FROM = 24

export function temperatureLevel(celsius: number): TemperatureLevel {
  if (celsius < COLD_BELOW) return 'cold'
  if (celsius < WARM_FROM) return 'ok'
  return 'warm'
}

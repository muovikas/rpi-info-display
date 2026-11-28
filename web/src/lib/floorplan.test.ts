import { describe, expect, it } from 'vitest'
import {
  HOUSE,
  PLAN_HEIGHT,
  PLAN_WIDTH,
  ROOMS,
  TERRACES,
  rotate,
  temperatureLevel,
  type Box,
} from './floorplan.ts'

describe('rotate', () => {
  it('turns the image 90° clockwise', () => {
    // A box at the image's top-left corner ends up at the plan's top-right.
    const box = rotate({ x1: 764, y1: 181, x2: 774, y2: 201 })
    expect(box).toEqual({ x: PLAN_WIDTH - 20, y: 0, width: 20, height: 10 })
  })

  it('keeps every room inside the plan', () => {
    for (const room of ROOMS) {
      const b = rotate(room.rect)
      expect(b.x).toBeGreaterThanOrEqual(0)
      expect(b.y).toBeGreaterThanOrEqual(0)
      expect(b.x + b.width).toBeLessThanOrEqual(PLAN_WIDTH)
      expect(b.y + b.height).toBeLessThanOrEqual(PLAN_HEIGHT)
    }
  })
})

describe('ROOMS', () => {
  it('fill the house without overlapping', () => {
    const area = (r: { x1: number; y1: number; x2: number; y2: number }) =>
      (r.x2 - r.x1) * (r.y2 - r.y1)
    const rooms = ROOMS.filter((r) => !r.detached && !r.outdoor).reduce(
      (sum, room) => sum + area(room.rect),
      0,
    )
    // Within 1 %: the traced wall lines are not perfectly straight.
    expect(Math.abs(rooms - area(HOUSE)) / area(HOUSE)).toBeLessThan(0.01)
  })

  it('keep the shed and the outdoor reading clear of everything else', () => {
    const separate = ROOMS.filter((r) => r.detached || r.outdoor)
    expect(separate.map((r) => r.id)).toEqual(['varasto', 'ulkona'])
    const overlaps = (a: Box, b: Box) =>
      a.x < b.x + b.width &&
      b.x < a.x + a.width &&
      a.y < b.y + b.height &&
      b.y < a.y + a.height
    for (const room of separate) {
      const others = [
        HOUSE,
        ...TERRACES,
        ...separate.filter((r) => r !== room).map((r) => r.rect),
      ]
      for (const other of others) {
        expect(overlaps(rotate(room.rect), rotate(other))).toBe(false)
      }
    }
  })

  it('have unique ids', () => {
    const ids = ROOMS.map((r) => r.id)
    expect(new Set(ids).size).toBe(ids.length)
  })
})

describe('temperatureLevel', () => {
  it('colors readings outside the comfortable range', () => {
    expect(temperatureLevel(18.9)).toBe('cold')
    expect(temperatureLevel(21.5)).toBe('ok')
    expect(temperatureLevel(24)).toBe('warm')
  })
})

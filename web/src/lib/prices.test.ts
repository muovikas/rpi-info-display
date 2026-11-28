import { describe, expect, it } from 'vitest'
import type { PriceSlot } from '../api/types.ts'
import { currentSlot, dayStats, niceCeil, priceLevel } from './prices.ts'

// 15-minute slots starting at local time `start`, one per price.
function slots(start: string, prices: number[]): PriceSlot[] {
  const t0 = new Date(start).getTime()
  return prices.map((price, i) => ({
    start: new Date(t0 + i * 15 * 60_000).toISOString(),
    end: new Date(t0 + (i + 1) * 15 * 60_000).toISOString(),
    price,
  }))
}

describe('priceLevel', () => {
  it('splits prices into cheap, medium and expensive', () => {
    expect(priceLevel(-0.5)).toBe('low')
    expect(priceLevel(4.99)).toBe('low')
    expect(priceLevel(5)).toBe('mid')
    expect(priceLevel(10)).toBe('high')
  })
})

describe('niceCeil', () => {
  it('rounds up to a tidy axis value', () => {
    expect(niceCeil(1.43)).toBe(1.5)
    expect(niceCeil(7.2)).toBe(8)
    expect(niceCeil(13)).toBe(15)
    expect(niceCeil(0.32)).toBe(0.4)
    expect(niceCeil(85)).toBe(100)
  })

  it('keeps values that are already tidy', () => {
    expect(niceCeil(1)).toBe(1)
    expect(niceCeil(20)).toBe(20)
  })

  it('returns 0 for zero or less', () => {
    expect(niceCeil(0)).toBe(0)
  })
})

describe('currentSlot', () => {
  const prices = slots('2026-10-26T10:00:00', [1, 2, 3])

  it('finds the slot containing now', () => {
    expect(currentSlot(prices, new Date('2026-10-26T10:20:00'))?.price).toBe(2)
    expect(currentSlot(prices, new Date('2026-10-26T10:15:00'))?.price).toBe(2)
  })

  it('returns undefined outside the data', () => {
    expect(currentSlot(prices, new Date('2026-10-26T11:00:00'))).toBeUndefined()
  })
})

describe('dayStats', () => {
  const prices = [
    ...slots('2026-10-26T23:30:00', [2, 4]),
    ...slots('2026-10-27T00:00:00', [-1, 7]),
  ]

  it('uses only the given local day', () => {
    expect(dayStats(prices, new Date('2026-10-26T12:00:00'))).toEqual({
      min: 2,
      max: 4,
      average: 3,
    })
    expect(dayStats(prices, new Date('2026-10-27T12:00:00'))).toEqual({
      min: -1,
      max: 7,
      average: 3,
    })
  })

  it('returns undefined for a day without prices', () => {
    expect(dayStats(prices, new Date('2026-10-28T12:00:00'))).toBeUndefined()
  })
})

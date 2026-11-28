// Electricity price helpers. Prices are c/kWh including VAT.

import type { PriceSlot } from '../api/types.ts'
import { isoDate } from './dates.ts'

// Color thresholds, c/kWh including VAT.
export const CHEAP_BELOW = 5
export const EXPENSIVE_FROM = 10

export type PriceLevel = 'low' | 'mid' | 'high'

export function priceLevel(price: number): PriceLevel {
  if (price < CHEAP_BELOW) return 'low'
  if (price < EXPENSIVE_FROM) return 'mid'
  return 'high'
}

/** The slot that contains `now`, if any. */
export function currentSlot(
  prices: PriceSlot[],
  now: Date,
): PriceSlot | undefined {
  const t = now.getTime()
  return prices.find(
    (p) => new Date(p.start).getTime() <= t && t < new Date(p.end).getTime(),
  )
}

// Steps for a tidy scale end, within each power of ten.
const NICE_STEPS = [1, 1.5, 2, 2.5, 3, 4, 5, 6, 8, 10]

/**
 * Rounds a positive value up to a tidy number for an axis label:
 * 1.43 -> 1.5, 7.2 -> 8, 13 -> 15, 0.32 -> 0.4.
 */
export function niceCeil(value: number): number {
  if (value <= 0) return 0
  const power = 10 ** Math.floor(Math.log10(value))
  const step = NICE_STEPS.find((s) => s * power >= value - 1e-9) ?? 10
  return Number((step * power).toPrecision(12)) // drop float noise like 0.30000000000000004
}

export type DayStats = { min: number; max: number; average: number }

/** Min, max and average for one local calendar day, if it has prices. */
export function dayStats(prices: PriceSlot[], day: Date): DayStats | undefined {
  const date = isoDate(day)
  const values = prices
    .filter((p) => isoDate(new Date(p.start)) === date)
    .map((p) => p.price)
  if (values.length === 0) return undefined
  return {
    min: Math.min(...values),
    max: Math.max(...values),
    average: values.reduce((sum, v) => sum + v, 0) / values.length,
  }
}

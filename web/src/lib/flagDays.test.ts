import { describe, expect, it } from 'vitest'
import { flagDayName, midsummerDay, nthSunday } from './flagDays.ts'

const day = (iso: string): Date => new Date(`${iso}T12:00:00`)

describe('flagDayName', () => {
  it('finds fixed flag days', () => {
    expect(flagDayName(day('2026-12-06'))).toBe('Itsenäisyyspäivä')
    expect(flagDayName(day('2026-02-28'))).toContain('Kalevalan päivä')
  })

  it('finds moving flag days', () => {
    expect(flagDayName(day('2026-05-10'))).toBe('Äitienpäivä')
    expect(flagDayName(day('2026-05-17'))).toBe('Kaatuneitten muistopäivä')
    expect(flagDayName(day('2026-06-20'))).toBe(
      'Juhannuspäivä, Suomen lipun päivä',
    )
    expect(flagDayName(day('2026-11-08'))).toBe('Isänpäivä')
  })

  it('returns null on ordinary days', () => {
    expect(flagDayName(day('2026-10-26'))).toBeNull()
  })
})

describe('nthSunday', () => {
  it('handles a month that starts on a Sunday', () => {
    // 1 Nov 2026 is a Sunday
    expect(nthSunday(2026, 10, 1).getDate()).toBe(1)
    expect(nthSunday(2026, 10, 2).getDate()).toBe(8)
  })
})

describe('midsummerDay', () => {
  it('is the Saturday between 20 and 26 June', () => {
    expect(midsummerDay(2026).getDate()).toBe(20)
    expect(midsummerDay(2027).getDate()).toBe(26)
    expect(midsummerDay(2028).getDate()).toBe(24)
  })
})

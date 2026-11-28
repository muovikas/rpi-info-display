import { describe, expect, it } from 'vitest'
import { formatDate, formatTime, isoDate } from './dates.ts'

const day = new Date('2026-12-06T09:05:00')

describe('dates', () => {
  it('formats the date with the plain weekday name', () => {
    expect(formatDate(day)).toBe('sunnuntai 6.12.2026')
  })

  it('formats the time with leading zeros', () => {
    expect(formatTime(day)).toBe('09:05')
  })

  it('formats the API date', () => {
    expect(isoDate(day)).toBe('2026-12-06')
  })
})

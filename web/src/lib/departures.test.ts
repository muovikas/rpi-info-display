import { describe, expect, it } from 'vitest'
import { formatDeparture } from './departures.ts'

const now = new Date('2026-10-26T22:20:00')
const inSeconds = (s: number) => new Date(now.getTime() + s * 1000)

describe('formatDeparture', () => {
  it('says "nyt" when the bus leaves within a minute or just left', () => {
    expect(formatDeparture(inSeconds(59), now)).toBe('nyt')
    expect(formatDeparture(inSeconds(-20), now)).toBe('nyt')
  })

  it('counts whole minutes within the hour', () => {
    expect(formatDeparture(inSeconds(60), now)).toBe('1 min')
    expect(formatDeparture(inSeconds(5 * 60 + 50), now)).toBe('5 min')
    expect(formatDeparture(inSeconds(59 * 60), now)).toBe('59 min')
  })

  it('shows the clock time an hour or more ahead', () => {
    expect(formatDeparture(inSeconds(66 * 60 + 47), now)).toBe('23:26')
  })
})

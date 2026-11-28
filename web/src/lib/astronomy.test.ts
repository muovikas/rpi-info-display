import { describe, expect, it } from 'vitest'
import {
  auroraText,
  compassName,
  formatCountdown,
  formatDayChange,
  formatDayLength,
  formatEventDate,
  moonPath,
  moonPhaseName,
  timeOrDash,
} from './astronomy.ts'

describe('moonPhaseName', () => {
  it.each([
    [0, 'Uusi kuu'],
    [359, 'Uusi kuu'],
    [45, 'Kasvava sirppi'],
    [90, 'Ensimmäinen neljännes'],
    [135, 'Kasvava kuu'],
    [180, 'Täysikuu'],
    [225, 'Vähenevä kuu'],
    [270, 'Viimeinen neljännes'],
    [315, 'Vähenevä sirppi'],
  ])('%d degrees is %s', (angle, name) => {
    expect(moonPhaseName(angle)).toBe(name)
  })
})

describe('moonPath', () => {
  // Which half of the edge, and which way the terminator bends: the flags are
  // what decides the picture. Growing crescent: lit edge right, narrow.
  it('lights the right side while growing, the left while waning', () => {
    expect(moonPath(45, 10)).toContain('A10,10 0 0,1 0,10')
    expect(moonPath(315, 10)).toContain('A10,10 0 0,0 0,10')
  })
  // The way back goes from the bottom to the top. Flag 0 passes on the right,
  // 1 on the left. A crescent's terminator is on the lit side of the middle.
  it('bends the terminator towards the lit edge for a crescent', () => {
    expect(moonPath(45, 10)).toMatch(/A7\.07,10 0 0,0 0,-10/) // lit right
    expect(moonPath(315, 10)).toMatch(/A7\.07,10 0 0,1 0,-10/) // lit left
  })
  it('bends it away for a nearly full moon', () => {
    expect(moonPath(135, 10)).toMatch(/A7\.07,10 0 0,1 0,-10/) // lit right
    expect(moonPath(225, 10)).toMatch(/A7\.07,10 0 0,0 0,-10/) // lit left
  })
  it('has a straight terminator at the quarters', () => {
    expect(moonPath(90, 10)).toContain('A0.00,10')
    expect(moonPath(270, 10)).toContain('A0.00,10')
  })
})

describe('compassName', () => {
  it.each([
    [0, 'pohjoisessa'],
    [359, 'pohjoisessa'],
    [90, 'idässä'],
    [178, 'etelässä'],
    [225, 'lounaassa'],
    [316, 'luoteessa'],
  ])('%d degrees is %s', (degrees, name) => {
    expect(compassName(degrees)).toBe(name)
  })
})

describe('texts', () => {
  it('formats the length of the day', () => {
    expect(formatDayLength(29860)).toBe('8 h 18 min')
    expect(formatDayLength(0)).toBe('0 h 0 min')
  })
  it('formats the daily change', () => {
    expect(formatDayChange(-333)).toBe('lyhenee 5 min 33 s')
    expect(formatDayChange(132)).toBe('pitenee 2 min 12 s')
    expect(formatDayChange(4)).toBe('pitenee 4 s')
    expect(formatDayChange(0)).toBe('ei muutu')
  })
  it('shows a dash for what does not happen', () => {
    expect(timeOrDash(null)).toBe('–')
  })
  it('rounds a time to the nearest minute', () => {
    const local = (hh: number, mm: number, ss: number) =>
      new Date(2026, 10, 3, hh, mm, ss).toISOString()
    expect(timeOrDash(local(16, 16, 53))).toBe('16:17')
    expect(timeOrDash(local(16, 16, 29))).toBe('16:16')
    expect(timeOrDash(local(23, 59, 40))).toBe('00:00')
  })
  it('names the aurora chances', () => {
    expect(auroraText('likely')).toBe('Todennäköisiä')
    expect(auroraText('possible')).toBe('Mahdollisia')
    expect(auroraText('unlikely')).toBe('Epätodennäköisiä')
  })
})

describe('event dates', () => {
  const today = new Date(2026, 10, 3, 20, 0) // 3.11.2026
  it('adds the year only when it differs', () => {
    expect(formatEventDate('2026-12-21', today)).toBe('21.12.')
    expect(formatEventDate('2027-08-02', today)).toBe('2.8.2027')
  })
  it('counts down', () => {
    expect(formatCountdown('2026-11-03', today)).toBe('tänään')
    expect(formatCountdown('2026-11-04', today)).toBe('huomenna')
    expect(formatCountdown('2026-11-17', today)).toBe('14 pv')
    expect(formatCountdown('2029-12-21', today)).toBe('3 v')
  })
})

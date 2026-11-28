import { describe, expect, it } from 'vitest'
import type { BrightnessStatus } from '../api/types.ts'
import {
  describeStatus,
  dimmerOpacity,
  formatMinutes,
  settingsOf,
  stepTime,
} from './brightness.ts'

const status: BrightnessStatus = {
  dayLevel: 100,
  nightLevel: 10,
  nightStart: 22 * 60,
  nightEnd: 6 * 60,
  night: true,
  level: 10,
  preview: false,
  hasControl: true,
  failed: false,
}

describe('formatMinutes', () => {
  it('pads hours and minutes', () => {
    expect(formatMinutes(0)).toBe('00:00')
    expect(formatMinutes(6 * 60 + 30)).toBe('06:30')
    expect(formatMinutes(22 * 60)).toBe('22:00')
  })
})

describe('stepTime', () => {
  it('moves in half hours', () => {
    expect(stepTime(22 * 60, 1)).toBe(22 * 60 + 30)
    expect(stepTime(22 * 60, -1)).toBe(21 * 60 + 30)
  })
  it('wraps around midnight both ways', () => {
    expect(stepTime(23 * 60 + 30, 1)).toBe(0)
    expect(stepTime(0, -1)).toBe(23 * 60 + 30)
  })
})

describe('settingsOf', () => {
  it('leaves out the status fields', () => {
    expect(settingsOf(status)).toEqual({
      dayLevel: 100,
      nightLevel: 10,
      nightStart: 1320,
      nightEnd: 360,
    })
  })
})

describe('describeStatus', () => {
  it('tells day and night apart', () => {
    expect(describeStatus(status)).toBe('Nyt: Yötila · kirkkaus 10 %')
    expect(describeStatus({ ...status, night: false, level: 100 })).toBe(
      'Nyt: Päivä · kirkkaus 100 %',
    )
  })
  it('tells a preview apart from the schedule', () => {
    const day = { ...status, night: false, preview: true }
    expect(describeStatus({ ...day, nightLevel: 30, level: 30 })).toBe(
      'Esikatselu: yön kirkkaus 30 %',
    )
    expect(describeStatus({ ...day, dayLevel: 80, level: 80 })).toBe(
      'Esikatselu: päivän kirkkaus 80 %',
    )
  })
  it('notes when night mode is off', () => {
    expect(describeStatus({ ...status, nightEnd: 1320, level: 100 })).toBe(
      'Ei yötilaa · kirkkaus 100 %',
    )
  })
})

describe('dimmerOpacity', () => {
  it('darkens only below 0', () => {
    expect(dimmerOpacity(50)).toBe(0)
    expect(dimmerOpacity(0)).toBe(0)
    expect(dimmerOpacity(-60)).toBe(0.6)
  })
})

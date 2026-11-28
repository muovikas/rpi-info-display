import { describe, expect, it } from 'vitest'
import { formatNumber } from './format.ts'
import { formatTemperature, symbolText } from './weather.ts'

describe('symbolText', () => {
  it('uses the same text for day and night symbols', () => {
    expect(symbolText(7)).toBe('Pilvistä')
    expect(symbolText(107)).toBe('Pilvistä')
    expect(symbolText(127)).toBe('Sadekuuroja')
  })

  it('returns an empty text for unknown codes', () => {
    expect(symbolText(99)).toBe('')
  })
})

describe('formatTemperature', () => {
  it('uses a decimal comma', () => {
    expect(formatTemperature(9.48, 1)).toBe('9,5°')
  })

  it('rounds to whole degrees by default', () => {
    expect(formatTemperature(10.6)).toBe('11°')
  })

  it('writes negative temperatures with a minus sign', () => {
    expect(formatTemperature(-3.4)).toMatch(/^[−-]3°$/)
  })

  it('never shows minus zero', () => {
    expect(formatTemperature(-0.2)).toBe('0°')
  })
})

describe('formatNumber', () => {
  it('uses a decimal comma', () => {
    expect(formatNumber(4.7, 1)).toBe('4,7')
  })
})

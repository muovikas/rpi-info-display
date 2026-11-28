import { describe, expect, it } from 'vitest'
import { tickerDuration } from './ticker.ts'

describe('tickerDuration', () => {
  it('grows with the text so the speed stays constant', () => {
    expect(tickerDuration('x'.repeat(700))).toBe(100)
    expect(tickerDuration('x'.repeat(1400))).toBe(200)
  })

  it('has a minimum for very short texts', () => {
    expect(tickerDuration('Lyhyt')).toBe(20)
  })
})

// News ticker timing.

// Average width of one character at the ticker's font size, in pixels.
const PX_PER_CHAR = 10
// Scrolling speed, pixels per second: readable without chasing the text.
const PX_PER_SECOND = 70
const MIN_SECONDS = 20

/**
 * How long one full pass of `text` takes, in seconds, so the speed stays
 * the same however many headlines there are.
 */
export function tickerDuration(text: string): number {
  const seconds = (text.length * PX_PER_CHAR) / PX_PER_SECOND
  return Math.max(MIN_SECONDS, Math.round(seconds))
}

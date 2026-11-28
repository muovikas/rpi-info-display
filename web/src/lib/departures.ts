// Bus departure helpers.

import { formatTime } from './dates.ts'

/**
 * When the bus leaves, as shown on screen: "nyt" (now) under a minute,
 * "5 min" within the hour, else the clock time "23:26".
 */
export function formatDeparture(expected: Date, now: Date): string {
  const minutes = Math.floor((expected.getTime() - now.getTime()) / 60_000)
  if (minutes < 1) return 'nyt'
  if (minutes < 60) return `${minutes} min`
  return formatTime(expected)
}

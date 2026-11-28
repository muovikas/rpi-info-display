import type { BrightnessSettings, BrightnessStatus } from '../api/types.ts'

// Same limits as server/internal/brightness: below 5 % some panels go black,
// so the day stays above that. The night goes below 0: the backlight stays
// at 0 and the page darkens the picture (see dimmerOpacity).
export const MIN_LEVEL = 5
export const MIN_NIGHT_LEVEL = -90
export const MAX_LEVEL = 100
/** The slider moves in steps of this many percent. */
export const LEVEL_STEP = 5
/** The − and + buttons move a time by this many minutes. */
export const TIME_STEP = 30

const DAY_MINUTES = 24 * 60

/** 1320 → "22:00" */
export function formatMinutes(minutes: number): string {
  const h = Math.floor(minutes / 60)
  const m = minutes % 60
  return `${String(h).padStart(2, '0')}:${String(m).padStart(2, '0')}`
}

/** Moves a time by `steps` × TIME_STEP, wrapping around midnight. */
export function stepTime(minutes: number, steps: number): number {
  const moved = minutes + steps * TIME_STEP
  // % can be negative in JavaScript (-30 % 1440 = -30), hence the + DAY.
  return ((moved % DAY_MINUTES) + DAY_MINUTES) % DAY_MINUTES
}

/** Just the settings, without the status fields, for saving. */
export function settingsOf(status: BrightnessSettings): BrightnessSettings {
  const { dayLevel, nightLevel, nightStart, nightEnd } = status
  return { dayLevel, nightLevel, nightStart, nightEnd }
}

/** How dark the night dimmer layer is: level -60 → 0.6, 0 and up → 0. */
export function dimmerOpacity(level: number): number {
  return level < 0 ? -level / 100 : 0
}

/** One line telling what the screen is doing now, in Finnish. */
export function describeStatus(status: BrightnessStatus): string {
  if (status.preview) {
    const which = status.level === status.nightLevel ? 'yön' : 'päivän'
    return `Esikatselu: ${which} kirkkaus ${status.level} %`
  }
  if (status.nightStart === status.nightEnd) {
    return `Ei yötilaa · kirkkaus ${status.level} %`
  }
  let mode = 'Päivä'
  if (status.night) mode = 'Yötila'
  return `Nyt: ${mode} · kirkkaus ${status.level} %`
}

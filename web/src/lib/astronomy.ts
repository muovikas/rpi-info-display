// Pure helpers for the sky screen: words and numbers for what the backend
// calculated (server/internal/astro). Finnish, as on-screen text is.

import { formatTime } from './dates.ts'

/**
 * A UTC time from the API as local "21:02", or "–" if it doesn't happen.
 * Rounded to the nearest minute, as almanacs do; the clock's own time isn't.
 */
export function timeOrDash(iso: string | null): string {
  if (!iso) return '–'
  return formatTime(new Date(new Date(iso).getTime() + 30_000))
}

/** Name of the moon's phase. Angle: 0 new, 90 first quarter, 180 full, 270 last. */
export function moonPhaseName(angle: number): string {
  const near = (target: number) => Math.abs(angle - target) < 6
  if (near(0) || near(360)) return 'Uusi kuu'
  if (near(90)) return 'Ensimmäinen neljännes'
  if (near(180)) return 'Täysikuu'
  if (near(270)) return 'Viimeinen neljännes'
  if (angle < 90) return 'Kasvava sirppi'
  if (angle < 180) return 'Kasvava kuu'
  if (angle < 270) return 'Vähenevä kuu'
  return 'Vähenevä sirppi'
}

/**
 * The lit part of the moon as an SVG path, for a disc of radius r centred on
 * (0, 0). It goes along the lit half of the edge and back along the terminator
 * (the line between light and shadow), which is half an ellipse. Seen from the
 * northern hemisphere a growing moon is lit from the right.
 */
export function moonPath(angle: number, r: number): string {
  const a = ((angle % 360) + 360) % 360
  const rx = Math.abs(Math.cos((a * Math.PI) / 180)) * r
  const waxing = a < 180
  const edge = waxing ? 1 : 0
  // Sweep flag: which way the terminator bends on its way back up.
  const crescent = a < 90 || a > 270
  const terminator = waxing === crescent ? 0 : 1
  return (
    `M0,${-r} A${r},${r} 0 0,${edge} 0,${r} ` +
    `A${rx.toFixed(2)},${r} 0 0,${terminator} 0,${-r} Z`
  )
}

/** Compass direction in eight names. Degrees clockwise from north. */
export function compassName(degrees: number): string {
  const names = [
    'pohjoisessa',
    'koillisessa',
    'idässä',
    'kaakossa',
    'etelässä',
    'lounaassa',
    'lännessä',
    'luoteessa',
  ]
  return names[Math.round(degrees / 45) % 8] ?? ''
}

/** Seconds as "8 h 18 min". */
export function formatDayLength(seconds: number): string {
  const minutes = Math.round(seconds / 60)
  return `${Math.floor(minutes / 60)} h ${minutes % 60} min`
}

/** "pitenee 2 min 12 s" or "lyhenee 5 min 33 s". */
export function formatDayChange(seconds: number): string {
  if (seconds === 0) return 'ei muutu'
  const abs = Math.abs(seconds)
  const min = Math.floor(abs / 60)
  const sec = abs % 60
  const amount = min > 0 ? `${min} min ${sec} s` : `${sec} s`
  return `${seconds > 0 ? 'pitenee' : 'lyhenee'} ${amount}`
}

/** A "YYYY-MM-DD" date as local noon: the time of day can't shift the date. */
function noonOf(iso: string): Date {
  return new Date(`${iso}T12:00:00`)
}

/** A "YYYY-MM-DD" date as "24.11.", with the year if it isn't today's. */
export function formatEventDate(iso: string, today: Date): string {
  const d = noonOf(iso)
  const shown = `${d.getDate()}.${d.getMonth() + 1}.`
  return d.getFullYear() === today.getFullYear()
    ? shown
    : `${shown}${d.getFullYear()}`
}

/** A UTC time as a local "24.11." like above. */
export function formatMoonDate(iso: string, today: Date): string {
  const d = new Date(iso)
  const shown = `${d.getDate()}.${d.getMonth() + 1}.`
  return d.getFullYear() === today.getFullYear()
    ? shown
    : `${shown}${d.getFullYear()}`
}

/** How far off a date is: "tänään", "huomenna", "18 pv", "2 v". */
export function formatCountdown(iso: string, today: Date): string {
  const from = new Date(
    today.getFullYear(),
    today.getMonth(),
    today.getDate(),
    12,
  )
  // Noon to noon, and rounded: a summer-time change can't move the count a day.
  const days = Math.round((noonOf(iso).getTime() - from.getTime()) / 86400_000)
  if (days <= 0) return 'tänään'
  if (days === 1) return 'huomenna'
  return days < 730 ? `${days} pv` : `${Math.round(days / 365.25)} v`
}

/** The aurora chance from the API in words. */
export function auroraText(chance: string): string {
  switch (chance) {
    case 'likely':
      return 'Todennäköisiä'
    case 'possible':
      return 'Mahdollisia'
    default:
      return 'Epätodennäköisiä'
  }
}

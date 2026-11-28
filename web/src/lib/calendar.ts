// Groups calendar events into days for the calendar box.

import type { CalendarEvent } from '../api/types.ts'
import { formatTime, isoDate } from './dates.ts'

export type DayGroup = {
  date: string // YYYY-MM-DD
  label: string // "Tänään", "Huomenna", "to 29.10."
  items: DayItem[]
}

export type DayItem = {
  key: string
  title: string
  time: string // "16:30–18:00", "koko päivä", "–10:00" (continues from earlier)
  ongoing: boolean
}

/**
 * Splits events into `days` days starting today. An event spanning several
 * days is listed on each of them. Today is always included (it may be
 * empty); other days only if they have events.
 */
export function groupByDay(
  events: CalendarEvent[],
  now: Date,
  days = 7,
): DayGroup[] {
  const groups: DayGroup[] = []
  for (let i = 0; i < days; i++) {
    const dayStart = new Date(
      now.getFullYear(),
      now.getMonth(),
      now.getDate() + i,
    )
    const dayEnd = new Date(
      now.getFullYear(),
      now.getMonth(),
      now.getDate() + i + 1,
    )

    const items = events
      .map((e) => ({ e, start: new Date(e.start), end: new Date(e.end) }))
      .filter(({ start, end }) => overlaps(start, end, dayStart, dayEnd))
      .sort((a, b) => sortKey(a.e, a.start) - sortKey(b.e, b.start))
      .map(({ e, start, end }) => ({
        key: `${e.title}-${e.start}`,
        title: e.title,
        time: timeText(e.allDay, start, end, dayStart, dayEnd),
        ongoing: !e.allDay && start <= now && now < end,
      }))

    if (i === 0 || items.length > 0) {
      groups.push({
        date: isoDate(dayStart),
        label: dayLabel(dayStart, i),
        items,
      })
    }
  }
  return groups
}

/**
 * Keeps the first `count` events (in day order). A day whose events are all
 * left out is dropped with its heading; an empty "today" stays (it shows
 * "Ei tapahtumia"). Returns the kept days and how many events were left out.
 * The calendar box finds `count` by measuring what fits on the screen.
 */
export function takeEvents(
  groups: DayGroup[],
  count: number,
): { groups: DayGroup[]; hidden: number } {
  const total = countEvents(groups)
  const kept: DayGroup[] = []
  let left = count
  for (const g of groups) {
    if (g.items.length === 0) {
      kept.push(g)
      continue
    }
    if (left <= 0) break
    const items = g.items.slice(0, left)
    kept.push({ ...g, items })
    left -= items.length
  }
  return { groups: kept, hidden: total - countEvents(kept) }
}

export function countEvents(groups: DayGroup[]): number {
  return groups.reduce((sum, g) => sum + g.items.length, 0)
}

function overlaps(start: Date, end: Date, dayStart: Date, dayEnd: Date) {
  if (end.getTime() === start.getTime())
    return start >= dayStart && start < dayEnd
  return start < dayEnd && end > dayStart
}

// All-day events first, then by start time.
function sortKey(e: CalendarEvent, start: Date) {
  return e.allDay ? -Infinity : start.getTime()
}

function timeText(
  allDay: boolean,
  start: Date,
  end: Date,
  dayStart: Date,
  dayEnd: Date,
): string {
  if (allDay) return 'koko päivä'
  const startsToday = start >= dayStart
  const endsToday = end <= dayEnd
  if (startsToday && endsToday) {
    return end > start
      ? `${formatTime(start)}–${formatTime(end)}`
      : formatTime(start)
  }
  if (startsToday) return `${formatTime(start)}–`
  if (endsToday) return `–${formatTime(end)}`
  return 'koko päivä'
}

function dayLabel(day: Date, offset: number): string {
  if (offset === 0) return 'Tänään'
  if (offset === 1) return 'Huomenna'
  const weekday = day.toLocaleDateString('fi-FI', { weekday: 'short' })
  return `${weekday} ${day.getDate()}.${day.getMonth() + 1}.`
}

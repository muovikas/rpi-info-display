import { describe, expect, it } from 'vitest'
import type { CalendarEvent } from '../api/types.ts'
import { countEvents, groupByDay, takeEvents } from './calendar.ts'

const now = new Date('2026-10-27T17:00:00') // Tuesday

function event(
  title: string,
  start: string,
  end: string,
  allDay = false,
): CalendarEvent {
  return {
    title,
    start: new Date(start).toISOString(),
    end: new Date(end).toISOString(),
    allDay,
  }
}

const events = [
  event('Jalkapallo', '2026-10-27T16:30:00', '2026-10-27T18:00:00'),
  event('Synttärit', '2026-10-27T00:00:00', '2026-10-28T00:00:00', true),
  event('Hammaslääkäri', '2026-10-28T10:00:00', '2026-10-28T11:00:00'),
  event('Mökkiviikonloppu', '2026-10-30T00:00:00', '2026-11-02T00:00:00', true),
  event('Yövuoro', '2026-10-29T22:00:00', '2026-10-30T06:00:00'),
]

describe('groupByDay', () => {
  const groups = groupByDay(events, now)
  const byLabel = Object.fromEntries(groups.map((g) => [g.label, g]))

  it('labels today and tomorrow, then weekday and date', () => {
    expect(groups.map((g) => g.label)).toEqual([
      'Tänään',
      'Huomenna',
      'to 29.10.',
      'pe 30.10.',
      'la 31.10.',
      'su 1.11.',
    ])
  })

  it('lists all-day events first and marks the one in progress', () => {
    expect(byLabel['Tänään']?.items).toEqual([
      expect.objectContaining({
        title: 'Synttärit',
        time: 'koko päivä',
        ongoing: false,
      }),
      expect.objectContaining({
        title: 'Jalkapallo',
        time: '16:30–18:00',
        ongoing: true,
      }),
    ])
  })

  it('shows a multi-day all-day event on each of its days', () => {
    for (const label of ['pe 30.10.', 'la 31.10.', 'su 1.11.']) {
      expect(byLabel[label]?.items.map((i) => i.title)).toContain(
        'Mökkiviikonloppu',
      )
    }
  })

  it('splits an event past midnight over two days', () => {
    expect(byLabel['to 29.10.']?.items[0]?.time).toBe('22:00–')
    const friday = byLabel['pe 30.10.']?.items.find(
      (i) => i.title === 'Yövuoro',
    )
    expect(friday?.time).toBe('–06:00')
  })

  it('keeps today even without events', () => {
    const empty = groupByDay([], now)
    expect(empty).toEqual([{ date: '2026-10-27', label: 'Tänään', items: [] }])
  })
})

describe('takeEvents', () => {
  const groups = groupByDay(events, now)
  const total = countEvents(groups)

  it('keeps everything when the count allows', () => {
    expect(takeEvents(groups, total)).toEqual({ groups, hidden: 0 })
    expect(takeEvents(groups, Infinity)).toEqual({ groups, hidden: 0 })
  })

  it('keeps the first events in day order and counts the rest', () => {
    const { groups: kept, hidden } = takeEvents(groups, 3)
    expect(kept.map((g) => [g.label, g.items.length])).toEqual([
      ['Tänään', 2],
      ['Huomenna', 1],
    ])
    expect(hidden).toBe(total - 3)
  })

  it('drops a day heading together with its last event', () => {
    const { groups: kept } = takeEvents(groups, 2)
    expect(kept.map((g) => g.label)).toEqual(['Tänään'])
  })

  it('keeps an empty today', () => {
    const later = groupByDay(events.slice(2), now)
    expect(later[0]?.items).toEqual([])
    const { groups: kept } = takeEvents(later, 0)
    expect(kept.map((g) => g.label)).toEqual(['Tänään'])
  })
})

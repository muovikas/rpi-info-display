import { useLayoutEffect, useRef, useState } from 'react'
import type { CalendarResponse } from '../api/types.ts'
import { useNow } from '../hooks/useNow.ts'
import { usePolling } from '../hooks/usePolling.ts'
import { countEvents, groupByDay, takeEvents } from '../lib/calendar.ts'
import { isoDate } from '../lib/dates.ts'
import { Todo } from './Todo.tsx'

// The backend refreshes the calendar every 10 minutes.
const REFRESH_MS = 2 * 60_000

// Left column: the family calendar for the coming 7 days, grouped by day.
export function CalendarBox() {
  const { data, failed } = usePolling<CalendarResponse>(
    '/api/calendar',
    REFRESH_MS,
  )
  // Once a minute: hides ended events and moves the "in progress" marker.
  const now = useNow(60_000)
  const listRef = useRef<HTMLDivElement>(null)

  const stillOn = (data?.events ?? []).filter((e) => new Date(e.end) > now)
  const allGroups = groupByDay(stillOn, now)
  const total = countEvents(allGroups)

  // How many events fit the box. Titles may wrap to two lines, so this is
  // measured rather than calculated: show everything, and while the list
  // sticks out of the box, show one event less. `signature` starts the
  // measuring again when the events or the day change.
  const signature = `${isoDate(now)} ${stillOn.map((e) => e.title + e.start).join('|')}`
  const [fit, setFit] = useState({ signature: '', count: Infinity })
  const count = fit.signature === signature ? fit.count : Infinity

  // useLayoutEffect runs after React has updated the page but before the
  // browser draws it, so the extra rounds of measuring never show on screen.
  // Measuring the page is the one case where setting state in an effect is
  // right: the size is only known after drawing.
  useLayoutEffect(() => {
    const list = listRef.current
    if (!list) return
    const overflows = list.scrollHeight > list.clientHeight + 1
    if (overflows && count > 0) {
      // eslint-disable-next-line react/set-state-in-effect
      setFit({ signature, count: Math.min(count, total) - 1 })
    }
  }, [signature, count, total, data])

  if (!data) return <Todo>{failed ? 'Kalenteria ei saatu' : 'Ladataan…'}</Todo>
  if (!data.configured) {
    return <Todo>Kalenteria ei ole asetettu (CALENDAR_ICS_URLS)</Todo>
  }

  const { groups, hidden } = takeEvents(allGroups, count)

  return (
    <div className="cal-list" ref={listRef}>
      {groups.map((day) => (
        <div key={day.date}>
          <div className="cal-day">{day.label}</div>
          {day.items.length === 0 && (
            <div className="cal-event cal-empty">Ei tapahtumia</div>
          )}
          {day.items.map((item) => (
            <div
              key={item.key}
              className={item.ongoing ? 'cal-event ongoing' : 'cal-event'}
            >
              <span className="cal-time">{item.time}</span>
              <span className="cal-title">{item.title}</span>
            </div>
          ))}
        </div>
      ))}
      {hidden > 0 && <div className="cal-more">+ {hidden} muuta</div>}
    </div>
  )
}

import { useNameday } from '../hooks/useNameday.ts'
import { useNow } from '../hooks/useNow.ts'
import { useToday } from '../hooks/useToday.ts'
import { formatDate, formatTime } from '../lib/dates.ts'
import { flagDayName } from '../lib/flagDays.ts'
import { FinnishFlag } from './FinnishFlag.tsx'
import { SkySummary } from './SkySummary.tsx'

// Top left: time with sunrise and sunset beside it, date, name day and flag day.
export function ClockBox() {
  const day = useToday()
  const names = useNameday(day)
  const flagDay = flagDayName(day)

  return (
    <>
      <div className="clock-row">
        <Time />
        <SkySummary day={day} />
      </div>
      <div className="date">{formatDate(day)}</div>
      <div className="nameday">
        Nimipäivä: <span className="nameday-names">{names}</span>
      </div>
      {flagDay && (
        <div className="flagday">
          <FinnishFlag />
          <span>{flagDay}</span>
        </div>
      )}
    </>
  )
}

// Separate component so that only the time re-renders every second.
function Time() {
  const now = useNow()
  return <div className="time">{formatTime(now)}</div>
}

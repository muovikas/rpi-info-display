import { useEffect, useState } from 'react'
import { isoDate, today } from '../lib/dates.ts'

// Today's date. Changes only at midnight (checked once a minute), so
// components using it re-render once a day, not every second.
export function useToday(): Date {
  const [day, setDay] = useState(today)

  useEffect(() => {
    const id = setInterval(() => {
      const current = today()
      setDay((shown) => (isoDate(shown) === isoDate(current) ? shown : current))
    }, 60_000)
    return () => clearInterval(id)
  }, [])

  return day
}

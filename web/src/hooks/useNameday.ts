import type { NamedayResponse } from '../api/types.ts'
import { isoDate } from '../lib/dates.ts'
import { usePolling } from './usePolling.ts'

// Name day text for a date: "…" while loading, "–" if it can't be fetched.
export function useNameday(day: Date): string {
  const { data, failed } = usePolling<NamedayResponse>(
    `/api/nameday?date=${isoDate(day)}`,
    6 * 60 * 60_000, // name days don't change; this is just a safety refresh
  )
  if (data) return data.names.join(', ') || '–'
  return failed ? '–' : '…'
}

import type { AstronomyResponse } from '../api/types.ts'
import { isoDate } from '../lib/dates.ts'
import { usePolling } from './usePolling.ts'

// The sky for a date. The moon and the aurora forecast change slowly, so a
// quarter of an hour is often enough. Undefined until the first answer.
export function useAstronomy(day: Date): AstronomyResponse | undefined {
  const { data } = usePolling<AstronomyResponse>(
    `/api/astronomy?date=${isoDate(day)}`,
    15 * 60_000,
  )
  return data
}

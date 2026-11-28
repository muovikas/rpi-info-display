import { useCallback, useEffect, useState } from 'react'
import { getJson } from '../api/getJson.ts'

const RETRY_MS = 60_000

export type Polled<T> = {
  /** The latest successful response; kept when a later fetch fails. */
  data: T | undefined
  /** True if the latest fetch failed. */
  failed: boolean
  /** Replaces `data` with a fresher copy, e.g. the answer to a change. */
  setData: (data: T) => void
}

/**
 * Fetches `path` from our backend now and every `intervalMs`. After a
 * failure it retries within a minute, keeping the previous data on screen.
 */
export function usePolling<T>(path: string, intervalMs: number): Polled<T> {
  const [state, setState] = useState<Omit<Polled<T>, 'setData'>>({
    data: undefined,
    failed: false,
  })
  // useCallback keeps the same function between renders, so components can
  // list it in their effects' dependencies without re-running them.
  const setData = useCallback(
    (data: T) => setState({ data, failed: false }),
    [],
  )

  useEffect(() => {
    let cancelled = false
    let timer: ReturnType<typeof setTimeout> | undefined

    const load = async () => {
      let wait = intervalMs
      try {
        const data = await getJson<T>(path)
        if (!cancelled) setState({ data, failed: false })
      } catch (err) {
        console.warn(`${path} failed`, err)
        if (!cancelled) setState((s) => ({ ...s, failed: true }))
        wait = Math.min(intervalMs, RETRY_MS)
      }
      if (!cancelled) timer = setTimeout(load, wait)
    }
    void load()

    return () => {
      cancelled = true
      clearTimeout(timer)
    }
  }, [path, intervalMs])

  return { ...state, setData }
}

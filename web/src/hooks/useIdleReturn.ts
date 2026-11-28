import { useEffect } from 'react'

/**
 * While `enabled`, calls `onIdle` once nobody has touched the screen for
 * `timeoutMs`. Every touch (or click) starts the wait again.
 * `onIdle` should be stable (wrap it in useCallback).
 */
export function useIdleReturn(
  enabled: boolean,
  onIdle: () => void,
  timeoutMs: number,
): void {
  useEffect(() => {
    if (!enabled) return
    let timer = setTimeout(onIdle, timeoutMs)
    const restart = () => {
      clearTimeout(timer)
      timer = setTimeout(onIdle, timeoutMs)
    }
    // "pointerdown" covers both finger touches and mouse clicks.
    window.addEventListener('pointerdown', restart)
    return () => {
      clearTimeout(timer)
      window.removeEventListener('pointerdown', restart)
    }
  }, [enabled, onIdle, timeoutMs])
}

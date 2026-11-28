import { useEffect, useState } from 'react'

// The current time, updated every `intervalMs` (default: every second).
//
// A "hook" is a function whose name starts with "use". It lets a component
// keep values between renders (useState) and run timers or fetches
// (useEffect). When the state changes, React re-renders the component.
export function useNow(intervalMs = 1000): Date {
  const [now, setNow] = useState(() => new Date())

  useEffect(() => {
    const id = setInterval(() => setNow(new Date()), intervalMs)
    return () => clearInterval(id) // cleanup when the component goes away
  }, [intervalMs])

  return now
}

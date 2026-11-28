/**
 * "Today" for the display, with a test override: add ?date=YYYY-MM-DD to the
 * address to pretend it is another day, e.g. /?date=2026-12-06.
 */
export function today(): Date {
  const testDate = new URLSearchParams(window.location.search).get('date')
  return testDate ? new Date(`${testDate}T12:00:00`) : new Date()
}

/** Local date as "YYYY-MM-DD" (the format our API uses). */
export function isoDate(d: Date): string {
  const mm = String(d.getMonth() + 1).padStart(2, '0')
  const dd = String(d.getDate()).padStart(2, '0')
  return `${d.getFullYear()}-${mm}-${dd}`
}

/** "21:02" */
export function formatTime(d: Date): string {
  const hh = String(d.getHours()).padStart(2, '0')
  const mm = String(d.getMinutes()).padStart(2, '0')
  return `${hh}:${mm}`
}

/** "sunnuntai 6.12.2026" */
export function formatDate(d: Date): string {
  // Formatted separately: combined, the browser writes "sunnuntaina 6.12.2026".
  const weekday = d.toLocaleDateString('fi-FI', { weekday: 'long' })
  return `${weekday} ${d.toLocaleDateString('fi-FI')}`
}

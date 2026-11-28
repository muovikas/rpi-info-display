import type { NewsResponse } from '../api/types.ts'
import { usePolling } from '../hooks/usePolling.ts'
import { tickerDuration } from '../lib/ticker.ts'
import { Todo } from './Todo.tsx'

// The backend refreshes the feed every 15 minutes.
const REFRESH_MS = 5 * 60_000

// Bottom strip: Yle headlines scrolling from right to left.
//
// How the endless scroll works: the headlines are written twice in a row,
// and a CSS animation (see .ticker-track in styles.css) slides the whole
// row left by half its width, then starts over. At that moment the second
// copy is exactly where the first one began, so the jump is invisible.
// A CSS transform animation runs on the graphics chip, light for the Pi.
export function NewsTicker() {
  const { data, failed } = usePolling<NewsResponse>('/api/news', REFRESH_MS)

  if (!data || data.headlines.length === 0) {
    return <Todo>{failed ? 'Uutisia ei saatu' : 'Ladataan…'}</Todo>
  }

  const titles = data.headlines.map((h) => h.title)
  const duration = tickerDuration(titles.join(' • '))

  return (
    <div className="ticker">
      <div
        className="ticker-track"
        style={{ animationDuration: `${duration}s` }}
      >
        {[0, 1].map((copy) => (
          <span className="ticker-copy" key={copy} aria-hidden={copy === 1}>
            {titles.map((title) => (
              <span className="ticker-item" key={title}>
                {title}
              </span>
            ))}
          </span>
        ))}
      </div>
    </div>
  )
}

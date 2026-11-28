import type { DeparturesResponse } from '../api/types.ts'
import { useNow } from '../hooks/useNow.ts'
import { usePolling } from '../hooks/usePolling.ts'
import { formatDeparture } from '../lib/departures.ts'
import { Todo } from './Todo.tsx'

// The backend refreshes real-time data every 30 seconds.
const REFRESH_MS = 30_000
const ROWS = 4 // what fits the box at a size readable across the room

// Right, middle: next Nysse departures from our stops (Digitransit).
export function BusBox() {
  const { data, failed } = usePolling<DeparturesResponse>(
    '/api/departures',
    REFRESH_MS,
  )
  // Minutes are recounted every 15 s; between fetches buses may leave.
  const now = useNow(15_000)

  if (!data) return <Todo>{failed ? 'Lähtöjä ei saatu' : 'Ladataan…'}</Todo>
  if (!data.configured) {
    return (
      <Todo>Digitransit-avainta ei ole asetettu (DIGITRANSIT_API_KEY)</Todo>
    )
  }

  const upcoming = data.departures
    .filter((d) => new Date(d.expected).getTime() > now.getTime() - 30_000)
    .slice(0, ROWS)

  return (
    <>
      {/* Required by the data licence (CC BY 4.0): name the source. */}
      <div className="source-note">
        Lähde: Digitransit, Tampereen seudun joukkoliikenne
      </div>
      {upcoming.length === 0 ? (
        <Todo>Ei lähtöjä lähiaikoina</Todo>
      ) : (
        <ul className="departures">
          {upcoming.map((d) => (
            <li className="departure" key={`${d.line}-${d.expected}-${d.stop}`}>
              <span className="bus-line">{d.line}</span>
              <span className="bus-headsign">{d.headsign}</span>
              <span className="bus-stop">{d.stopName}</span>
              <span className="bus-time">
                {d.realtime && (
                  <span className="bus-realtime" title="Reaaliaikainen">
                    ●
                  </span>
                )}
                {formatDeparture(new Date(d.expected), now)}
              </span>
            </li>
          ))}
        </ul>
      )}
    </>
  )
}

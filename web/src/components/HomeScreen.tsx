import type { RoomReading, RoomsResponse } from '../api/types.ts'
import { usePolling } from '../hooks/usePolling.ts'
import { FloorPlan } from './FloorPlan.tsx'
import { Widget } from './Widget.tsx'

// The backend reads Home Assistant every 30 seconds.
const REFRESH_MS = 30_000

// Second screen: the floor plan with each room's temperature and humidity
// from the local Home Assistant.
export function HomeScreen() {
  const { data, failed } = usePolling<RoomsResponse>('/api/rooms', REFRESH_MS)

  const readings = new Map<string, RoomReading>(
    (data?.rooms ?? []).map((r) => [r.id, r]),
  )
  let note = ''
  if (!data) note = failed ? 'Lämpötiloja ei saatu' : 'Ladataan…'
  else if (!data.configured)
    note = 'Home Assistant ei ole asetettu (HA_URL, HA_TOKEN)'
  else if (failed)
    note = 'Yhteys Home Assistantiin katkesi, näytetään viimeisimmät arvot'

  return (
    <div className="home-screen">
      <Widget className="box-home" title="Koti · lämpötila ja kosteus">
        {note && <div className="source-note">{note}</div>}
        <FloorPlan readings={readings} />
      </Widget>
    </div>
  )
}

import { useAstronomy } from '../hooks/useAstronomy.ts'
import { timeOrDash } from '../lib/astronomy.ts'

type Props = { day: Date }

// Beside the clock: sunrise and sunset. The rest is on the Taivas tab.
// Nothing is shown before the first answer.
export function SkySummary({ day }: Props) {
  const sky = useAstronomy(day)
  if (!sky) return null
  const { sun } = sky
  return (
    <dl className="sky-summary">
      <dt>Nousu</dt>
      <dd>{timeOrDash(sun.rise)}</dd>
      <dt>Lasku</dt>
      <dd>{timeOrDash(sun.set)}</dd>
    </dl>
  )
}

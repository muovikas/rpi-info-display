import type { BrightnessStatus } from '../api/types.ts'
import type { Polled } from '../hooks/usePolling.ts'
import { dimmerOpacity } from '../lib/brightness.ts'

type Props = {
  brightness: Polled<BrightnessStatus>
}

// Night brightness below 0 %: the backlight is already at its lowest, so a
// black layer over the whole display darkens the picture further. It is
// partly see-through (opacity) and ignores touches ("pointer-events: none"
// in styles.css), so everything under it works as usual.
export function Dimmer({ brightness }: Props) {
  const opacity = dimmerOpacity(brightness.data?.level ?? 0)
  if (opacity === 0) return null
  return <div className="dimmer" style={{ opacity }} />
}

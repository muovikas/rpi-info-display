import type { PriceSlot } from '../api/types.ts'
import { formatNumber } from '../lib/format.ts'
import { niceCeil, priceLevel } from '../lib/prices.ts'

// Drawing size in SVG units; the SVG scales to the box width.
const WIDTH = 628
const AXIS_WIDTH = 34 // left margin for the Y scale labels
const TOP_PAD = 7 // room for the top label, which is centered on its line
const BARS_HEIGHT = 74
const LABELS_HEIGHT = 18
const BAR_GAP = 0.6
const MIN_LABEL_GAP = 14 // vertical room needed between two scale labels
const PLOT_WIDTH = WIDTH - AXIS_WIDTH

type Props = {
  prices: PriceSlot[]
  now: Date
}

// Bar chart of the 15-minute prices, drawn as plain SVG (no chart library):
// one <rect> per slot, colored by price level. Past slots are dimmed and the
// current one is highlighted. Y scale on the left (top and bottom value),
// hour labels every 6 hours and the weekday at midnight.
export function PriceChart({ prices, now }: Props) {
  if (prices.length === 0) return null

  const values = prices.map((p) => p.price)
  // Scale ends rounded to tidy values; at least 1 c so a flat day isn't stretched.
  const top = niceCeil(Math.max(...values, 1))
  // Below zero only if prices go negative. `|| 0` turns -0 into 0 ("−0,0").
  const bottom = -niceCeil(-Math.min(...values, 0)) || 0
  const y = (value: number) =>
    TOP_PAD + BARS_HEIGHT - ((value - bottom) / (top - bottom)) * BARS_HEIGHT
  const zeroY = y(0)
  const barWidth = PLOT_WIDTH / prices.length
  const x = (i: number) => AXIS_WIDTH + i * barWidth
  const t = now.getTime()

  // Y scale lines: top, bottom, and zero if it lies between them. The zero
  // line always shows; its label only if it doesn't collide with another.
  const scale = bottom < 0 ? [top, 0, bottom] : [top, bottom]
  const showLabel = (value: number) =>
    value !== 0 ||
    bottom === 0 ||
    Math.min(y(bottom) - zeroY, zeroY - y(top)) >= MIN_LABEL_GAP

  return (
    <svg
      className="price-chart"
      viewBox={`0 0 ${WIDTH} ${TOP_PAD + BARS_HEIGHT + LABELS_HEIGHT}`}
      aria-hidden="true"
    >
      {scale.map((value) => (
        <g key={`scale-${value}`}>
          <line
            className={value === 0 ? 'price-zero' : 'price-grid'}
            x1={AXIS_WIDTH}
            x2={WIDTH}
            y1={y(value)}
            y2={y(value)}
          />
          {showLabel(value) && (
            <text
              className="price-label"
              x={AXIS_WIDTH - 5}
              y={y(value) + 4}
              textAnchor="end"
            >
              {formatScale(value, top)}
            </text>
          )}
        </g>
      ))}

      {prices.map((p, i) => {
        const start = new Date(p.start)
        const past = new Date(p.end).getTime() <= t
        const current = start.getTime() <= t && !past
        const barY = Math.min(y(p.price), zeroY)
        const className = current
          ? 'price-bar current'
          : `price-bar ${priceLevel(p.price)}${past ? ' past' : ''}`
        return (
          <rect
            key={p.start}
            className={className}
            x={x(i)}
            y={barY}
            width={barWidth - BAR_GAP}
            height={Math.max(Math.abs(y(p.price) - zeroY), 1)}
          />
        )
      })}

      {prices.map((p, i) => {
        const start = new Date(p.start)
        if (start.getMinutes() !== 0 || start.getHours() % 6 !== 0) return null
        const newDay = start.getHours() === 0 && i > 0
        return (
          <g key={`label-${p.start}`}>
            {newDay && (
              <line
                className="price-day-line"
                x1={x(i)}
                x2={x(i)}
                y1={TOP_PAD}
                y2={TOP_PAD + BARS_HEIGHT}
              />
            )}
            <text
              className="price-label"
              x={x(i) + 2}
              y={TOP_PAD + BARS_HEIGHT + LABELS_HEIGHT - 3}
            >
              {newDay
                ? start.toLocaleDateString('fi-FI', { weekday: 'short' })
                : String(start.getHours()).padStart(2, '0')}
            </text>
          </g>
        )
      })}
    </svg>
  )
}

// Scale label: one decimal on a small scale ("1,5"), whole cents otherwise ("15").
function formatScale(value: number, top: number): string {
  return formatNumber(value, top < 10 ? 1 : 0)
}

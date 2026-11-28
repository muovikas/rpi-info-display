import type { ElectricityResponse } from '../api/types.ts'
import { useNow } from '../hooks/useNow.ts'
import { usePolling } from '../hooks/usePolling.ts'
import { currentSlot, dayStats, priceLevel } from '../lib/prices.ts'
import { formatNumber } from '../lib/format.ts'
import { PriceChart } from './PriceChart.tsx'
import { Todo } from './Todo.tsx'

// The backend refreshes from Elering every hour.
const REFRESH_MS = 5 * 60_000

// Right, bottom: spot electricity price now, today's range and a chart of
// today and tomorrow.
export function PowerBox() {
  const { data, failed } = usePolling<ElectricityResponse>(
    '/api/electricity',
    REFRESH_MS,
  )
  // Once a minute is enough to move the "now" marker between 15-min slots.
  const now = useNow(60_000)

  if (!data) return <Todo>{failed ? 'Hintoja ei saatu' : 'Ladataan…'}</Todo>

  const current = currentSlot(data.prices, now)
  const today = dayStats(data.prices, now)
  const tomorrow = dayStats(data.prices, new Date(now.getTime() + 86_400_000))

  return (
    <>
      <div className="price-stats">
        <span className="price-now">
          {current ? (
            <>
              <span className={`price-now-value ${priceLevel(current.price)}`}>
                {formatNumber(current.price, 2)}
              </span>{' '}
              c
            </>
          ) : (
            '–'
          )}
        </span>
        {today && (
          <span>
            Tänään {formatNumber(today.min, 1)}–{formatNumber(today.max, 1)} ·
            ka {formatNumber(today.average, 1)}
          </span>
        )}
        {tomorrow && (
          <span>Huomenna ka {formatNumber(tomorrow.average, 1)}</span>
        )}
        <span className="price-vat">
          sis. alv {formatNumber(data.vatPercent, 1)} %
        </span>
      </div>
      <PriceChart prices={data.prices} now={now} />
    </>
  )
}

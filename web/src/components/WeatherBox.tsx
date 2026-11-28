import type { CurrentWeather, WeatherResponse } from '../api/types.ts'
import { usePolling } from '../hooks/usePolling.ts'
import { formatNumber } from '../lib/format.ts'
import { formatTemperature, symbolText } from '../lib/weather.ts'
import { Todo } from './Todo.tsx'
import { WeatherIcon } from './WeatherIcon.tsx'

// The backend refreshes from FMI every 15 minutes; checking every 5 is plenty.
const REFRESH_MS = 5 * 60_000

// Top right: current weather, the next hours and the next days (FMI).
export function WeatherBox() {
  const { data, failed } = usePolling<WeatherResponse>(
    '/api/weather',
    REFRESH_MS,
  )
  if (!data) return <Todo>{failed ? 'Säätietoja ei saatu' : 'Ladataan…'}</Todo>

  return (
    <>
      {/* Required by FMI's open data licence (CC BY 4.0): name the licensor
          and the dataset. https://www.ilmatieteenlaitos.fi/avoin-data-lisenssi */}
      <div className="source-note">
        Lähde: Ilmatieteen laitoksen avoin data, säähavainnot ja -ennuste
      </div>
      <Current current={data.current} place={data.place} />
      <div className="forecast">
        {data.hourly.map((h) => (
          <div className="forecast-col" key={h.time}>
            <div className="forecast-label">{formatHour(h.time)}</div>
            <WeatherIcon symbol={h.symbol} size={48} />
            <div className="forecast-temp">
              {formatTemperature(h.temperature)}
            </div>
          </div>
        ))}
        <div className="forecast-divider" />
        {data.daily.map((d) => (
          <div className="forecast-col" key={d.date}>
            <div className="forecast-label">{formatWeekday(d.date)}</div>
            <WeatherIcon symbol={d.symbol} size={48} />
            <div className="forecast-temp">
              {formatTemperature(d.maxTemperature)}
              <span className="forecast-min">
                {' '}
                {formatTemperature(d.minTemperature)}
              </span>
            </div>
          </div>
        ))}
      </div>
    </>
  )
}

function Current({
  current,
  place,
}: {
  current: CurrentWeather
  place: string
}) {
  return (
    <div className="weather-now">
      <WeatherIcon symbol={current.symbol} size={96} />
      <div className="weather-now-temp">
        {current.temperature === null
          ? '–'
          : formatTemperature(current.temperature, 1)}
      </div>
      <div className="weather-now-details">
        <div className="weather-now-text">{symbolText(current.symbol)}</div>
        <div className="weather-now-extra">
          {current.windSpeed !== null && (
            <span>
              {current.windDirection !== null && (
                <WindArrow direction={current.windDirection} />
              )}
              {formatNumber(current.windSpeed)} m/s
            </span>
          )}
          {current.humidity !== null && (
            <span>Kosteus {formatNumber(current.humidity)} %</span>
          )}
          <span>{place}</span>
        </div>
      </div>
    </div>
  )
}

// Arrow pointing where the wind blows to (FMI reports where it comes from).
function WindArrow({ direction }: { direction: number }) {
  return (
    <span
      className="wind-arrow"
      style={{ transform: `rotate(${direction + 180}deg)` }}
      aria-hidden="true"
    >
      ↑
    </span>
  )
}

/** "03" */
function formatHour(iso: string): string {
  return String(new Date(iso).getHours()).padStart(2, '0')
}

/** "ti" for a YYYY-MM-DD date */
function formatWeekday(date: string): string {
  return new Date(`${date}T12:00:00`).toLocaleDateString('fi-FI', {
    weekday: 'short',
  })
}

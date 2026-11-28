import { symbolText } from '../lib/weather.ts'

type Props = {
  symbol: number
  size: number
}

// FMI SmartSymbol icon from public/weather-icons/<symbol>.svg.
// Night versions (symbol + 100) exist for most icons; if one is missing,
// fall back to the day icon.
export function WeatherIcon({ symbol, size }: Props) {
  return (
    <img
      className="weather-icon"
      src={`/weather-icons/${symbol}.svg`}
      width={size}
      height={size}
      alt={symbolText(symbol)}
      onError={(e) => {
        const img = e.currentTarget
        const daySrc = `/weather-icons/${symbol % 100}.svg`
        if (symbol > 100 && !img.src.endsWith(daySrc)) img.src = daySrc
      }}
    />
  )
}

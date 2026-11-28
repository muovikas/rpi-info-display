import { BusBox } from './BusBox.tsx'
import { CalendarBox } from './CalendarBox.tsx'
import { ClockBox } from './ClockBox.tsx'
import { NewsTicker } from './NewsTicker.tsx'
import { PowerBox } from './PowerBox.tsx'
import { WeatherBox } from './WeatherBox.tsx'
import { Widget } from './Widget.tsx'

// The info display: a grid of boxes. Box positions are set in styles.css.
export function InfoScreen() {
  return (
    <div className="screen">
      <Widget className="box-clock">
        <ClockBox />
      </Widget>

      <Widget className="box-calendar" title="Kalenteri">
        <CalendarBox />
      </Widget>

      <Widget className="box-weather" title="Sää">
        <WeatherBox />
      </Widget>

      <Widget className="box-bus" title="Nysse">
        <BusBox />
      </Widget>

      <Widget className="box-power" title="Sähkö c/kWh">
        <PowerBox />
      </Widget>

      <Widget className="box-ticker">
        <span className="ticker-label">YLE</span>
        <NewsTicker />
      </Widget>
    </div>
  )
}

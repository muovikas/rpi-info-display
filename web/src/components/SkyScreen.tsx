import type { AstronomyResponse, Planet, SkyEvent } from '../api/types.ts'
import { useAstronomy } from '../hooks/useAstronomy.ts'
import { useToday } from '../hooks/useToday.ts'
import {
  auroraText,
  compassName,
  formatCountdown,
  formatDayChange,
  formatDayLength,
  formatEventDate,
  formatMoonDate,
  moonPath,
  moonPhaseName,
  timeOrDash,
} from '../lib/astronomy.ts'
import { Widget } from './Widget.tsx'

// The Taivas tab: everything calculated for the place, plus the aurora forecast.
export function SkyScreen() {
  const day = useToday()
  const sky = useAstronomy(day)

  return (
    <div className="sky-screen">
      <Widget className="box-sun" title="Aurinko">
        {sky ? <SunFacts sky={sky} /> : <NoData />}
      </Widget>
      <Widget className="box-moon" title="Kuu">
        {sky ? <MoonFacts sky={sky} day={day} /> : <NoData />}
      </Widget>
      <Widget className="box-aurora" title="Revontulet">
        {sky ? <AuroraFacts sky={sky} /> : <NoData />}
      </Widget>
      <Widget className="box-planets" title="Planeetat tänä yönä">
        {sky ? <Planets sky={sky} /> : <NoData />}
      </Widget>
      <Widget className="box-events" title="Tulossa">
        {sky ? <Events events={sky.events} day={day} /> : <NoData />}
      </Widget>
    </div>
  )
}

function NoData() {
  return <p className="todo">–</p>
}

function SunFacts({ sky }: { sky: AstronomyResponse }) {
  const { sun } = sky
  return (
    <>
      <div className="sky-big">
        {timeOrDash(sun.rise)}–{timeOrDash(sun.set)}
      </div>
      <dl className="sky-facts">
        <dt>Päivän pituus</dt>
        <dd>{formatDayLength(sun.dayLength)}</dd>
        <dt>Muutos</dt>
        <dd>{formatDayChange(sun.dayLengthChange)}</dd>
        <dt>Korkeimmillaan</dt>
        <dd>
          {timeOrDash(sun.noon)}, {Math.round(sun.noonAlt)}°
        </dd>
        <dt>Valoisaa</dt>
        <dd>
          {sun.dawn && sun.dusk
            ? `${timeOrDash(sun.dawn)}–${timeOrDash(sun.dusk)}`
            : 'koko yön'}
        </dd>
        <dt>Täysin pimeä</dt>
        <dd>
          {sun.darkFrom && sun.darkTo
            ? `${timeOrDash(sun.darkFrom)}–${timeOrDash(sun.darkTo)}`
            : 'ei pimene'}
        </dd>
      </dl>
    </>
  )
}

function MoonFacts({ sky, day }: { sky: AstronomyResponse; day: Date }) {
  const { moon } = sky
  return (
    <>
      <div className="moon-head">
        <svg viewBox="-22 -22 44 44" className="moon-disc" aria-hidden="true">
          <circle r="20" className="moon-dark" />
          <path d={moonPath(moon.phaseAngle, 20)} className="moon-lit" />
        </svg>
        <div>
          <div className="moon-name">{moonPhaseName(moon.phaseAngle)}</div>
          <div className="moon-lit-share">
            {Math.round(moon.illumination * 100)} % valaistu
          </div>
        </div>
      </div>
      <dl className="sky-facts">
        <dt>Nousee</dt>
        <dd>{moon.rise ? timeOrDash(moon.rise) : 'ei tänään'}</dd>
        <dt>Laskee</dt>
        <dd>{moon.set ? timeOrDash(moon.set) : 'ei tänään'}</dd>
        <dt>Uusi kuu</dt>
        <dd>{formatMoonDate(moon.nextNew, day)}</dd>
        <dt>Täysikuu</dt>
        <dd>{formatMoonDate(moon.nextFull, day)}</dd>
      </dl>
    </>
  )
}

function AuroraFacts({ sky }: { sky: AstronomyResponse }) {
  if (!sky.aurora) return <NoData />
  const { kp, maxKp, chance } = sky.aurora
  return (
    <>
      <div className={`aurora-chance aurora-${chance}`}>
        {auroraText(chance)}
      </div>
      <dl className="sky-facts">
        <dt>Aktiivisuus nyt</dt>
        <dd>Kp {kp.toFixed(1)}</dd>
        <dt>24 h huippu</dt>
        <dd>Kp {maxKp.toFixed(1)}</dd>
      </dl>
      <p className="sky-note">
        Etelä-Suomessa näkyvät yleensä Kp 4–5:stä alkaen, kun on pimeää ja
        selkeää.
      </p>
      <p className="sky-source">Lähde: NOAA SWPC</p>
    </>
  )
}

function Planets({ sky }: { sky: AstronomyResponse }) {
  // Without a civil twilight the night is too light for any planet.
  if (!sky.sun.dusk) return <p className="sky-note">Yö on liian valoisa.</p>
  return (
    <ul className="sky-list">
      {sky.planets.map((p) => (
        <PlanetRow key={p.name} planet={p} />
      ))}
    </ul>
  )
}

function PlanetRow({ planet: p }: { planet: Planet }) {
  return (
    <li className={p.visible ? 'sky-row' : 'sky-row sky-row-off'}>
      <span className="sky-row-name">{p.name}</span>
      {p.visible ? (
        <span>
          {timeOrDash(p.from)}–{timeOrDash(p.to)}, parhaiten{' '}
          {timeOrDash(p.bestAt)} {compassName(p.az)}, {Math.round(p.alt)}°
        </span>
      ) : (
        <span>ei näy</span>
      )}
    </li>
  )
}

function Events({ events, day }: { events: SkyEvent[]; day: Date }) {
  return (
    <ul className="sky-list">
      {events.map((e) => (
        <li key={`${e.date}-${e.name}`} className="sky-row">
          <span className="sky-row-date">{formatEventDate(e.date, day)}</span>
          <span className="sky-event">
            <span>
              {e.name}
              {e.time && ` klo ${timeOrDash(e.time)}`}
            </span>
            <span className="sky-event-note">{e.note}</span>
          </span>
          <span className="sky-row-count">{formatCountdown(e.date, day)}</span>
        </li>
      ))}
    </ul>
  )
}

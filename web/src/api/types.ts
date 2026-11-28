// Shapes of the JSON our Go backend sends. Keep in sync with the Go structs
// (the json:"..." tags give the field names). Times are ISO strings in UTC.

/** GET /api/nameday?date=YYYY-MM-DD (server/api.go) */
export type NamedayResponse = {
  date: string
  names: string[]
}

/** GET /api/astronomy?date=YYYY-MM-DD (server/internal/astro/summary.go) */
export type AstronomyResponse = {
  date: string
  place: string
  sun: Sun
  moon: Moon
  planets: Planet[]
  events: SkyEvent[]
  /** Null before the first successful forecast from NOAA. */
  aurora: AuroraForecast | null
}

/** A time is null if it doesn't happen on that day. */
export type Sun = {
  rise: string | null
  set: string | null
  noon: string
  noonAlt: number
  dawn: string | null
  dusk: string | null
  darkFrom: string | null
  darkTo: string | null
  /** Seconds, and the change from yesterday in seconds. */
  dayLength: number
  dayLengthChange: number
}

export type Moon = {
  /** 0 new moon, 90 first quarter, 180 full, 270 last quarter. */
  phaseAngle: number
  /** Lit part of the disc, 0..1. */
  illumination: number
  rise: string | null
  set: string | null
  nextNew: string
  nextFull: string
}

/** In the coming night. Visible: at least 10 degrees up in a dark enough sky. */
export type Planet = {
  name: string
  visible: boolean
  from: string | null
  to: string | null
  bestAt: string | null
  alt: number
  az: number
}

export type SkyEvent = {
  /** Local date, YYYY-MM-DD. */
  date: string
  /** Null if only the date is known. */
  time: string | null
  kind: 'season' | 'eclipse' | 'meteors'
  name: string
  note: string
}

/** server/internal/aurora/aurora.go */
export type AuroraForecast = {
  kp: number
  maxKp: number
  chance: 'unlikely' | 'possible' | 'likely'
}

/** GET /api/weather (server/internal/weather/weather.go) */
export type WeatherResponse = {
  place: string
  current: CurrentWeather
  hourly: ForecastHour[]
  daily: ForecastDay[]
}

/** Measured values; null when the station didn't report them. */
export type CurrentWeather = {
  time: string
  temperature: number | null
  windSpeed: number | null
  /** Degrees, where the wind blows from (0 = north, 90 = east). */
  windDirection: number | null
  humidity: number | null
  /** FMI SmartSymbol for this hour (+100 at night). */
  symbol: number
}

/** server/internal/fmi/fmi.go */
export type ForecastHour = {
  time: string
  temperature: number
  windSpeed: number
  precipitation: number
  symbol: number
}

/** GET /api/electricity (server/internal/electricity/electricity.go) */
export type ElectricityResponse = {
  vatPercent: number
  /** From the start of today; tomorrow's appear around 14:00. */
  prices: PriceSlot[]
}

/** One 15-minute slot, price in c/kWh including VAT. */
export type PriceSlot = {
  start: string
  end: string
  price: number
}

/** GET /api/departures (server/internal/departures/departures.go) */
export type DeparturesResponse = {
  /** False if no Digitransit API key is set on the server. */
  configured: boolean
  /** Sorted by expected time; each trip once, at the first of our stops. */
  departures: Departure[]
}

export type Departure = {
  stop: string
  stopName: string
  line: string
  headsign: string
  scheduled: string
  /** Real-time estimate if the bus is on its way, else the scheduled time. */
  expected: string
  realtime: boolean
}

/** GET /api/calendar (server/internal/calendar/calendar.go) */
export type CalendarResponse = {
  /** False if no iCal address is set on the server. */
  configured: boolean
  /** From now until the end of the 7th day; ended events left out. */
  events: CalendarEvent[]
}

export type CalendarEvent = {
  title: string
  start: string
  /** Exclusive: an all-day event on 27.10. ends 28.10. 00:00. */
  end: string
  allDay: boolean
}

/** GET /api/news (server/internal/rss/rss.go) */
export type NewsResponse = {
  /** In feed order (Yle's main headlines: most important first). */
  headlines: Headline[]
}

export type Headline = {
  /** Shown as is: Yle's terms forbid modifying the headlines. */
  title: string
  link: string
  published: string
}

/** GET /api/rooms (server/internal/rooms/rooms.go) */
export type RoomsResponse = {
  /** False if Home Assistant is not set up on the server. */
  configured: boolean
  rooms: RoomReading[]
}

/** Latest readings of one room; null if there is no value. */
export type RoomReading = {
  id: string
  temperature: number | null
  humidity: number | null
  /** The room's heater on a smart plug; null if none (or not answering). */
  heater: { on: boolean; power: number | null } | null
  /** Values whose sensor is set up but gives no reading (e.g. dead battery). */
  noConnection: ('temperature' | 'humidity' | 'heater')[]
}

export type ForecastDay = {
  /** YYYY-MM-DD */
  date: string
  minTemperature: number
  maxTemperature: number
  symbol: number
}

/** The Settings tab's choices (server/internal/brightness/brightness.go). */
export type BrightnessSettings = {
  /** Percent, MIN_LEVEL–100. */
  dayLevel: number
  /** Percent, MIN_NIGHT_LEVEL (-90)–100. Below 0 the page darkens the picture. */
  nightLevel: number
  /** Minutes after midnight (1320 = 22:00). */
  nightStart: number
  nightEnd: number
}

/** GET/PUT /api/brightness */
export type BrightnessStatus = BrightnessSettings & {
  /** It is night by the schedule. */
  night: boolean
  /** The level the screen should have now (below 0: the page's dimmer). */
  level: number
  /** A slider just moved: `level` is its level for a few seconds. */
  preview: boolean
  /** False if ddcutil is not installed on the server (e.g. on the PC). */
  hasControl: boolean
  /** True if the last change of level failed (e.g. the panel didn't answer). */
  failed: boolean
}

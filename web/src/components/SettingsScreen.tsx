import { useEffect, useState } from 'react'
import { getJson } from '../api/getJson.ts'
import { sendJson } from '../api/sendJson.ts'
import type { BrightnessSettings, BrightnessStatus } from '../api/types.ts'
import type { Polled } from '../hooks/usePolling.ts'
import {
  describeStatus,
  formatMinutes,
  LEVEL_STEP,
  MAX_LEVEL,
  MIN_LEVEL,
  MIN_NIGHT_LEVEL,
  settingsOf,
  stepTime,
} from '../lib/brightness.ts'
import { Widget } from './Widget.tsx'

// Changes are saved this long after the last move of a slider, so dragging
// sends a few requests, not one per pixel (ddcutil takes ~½ s per change).
const SAVE_DELAY_MS = 400
// The backend shows a moved slider's level for 5 s; ask again just after, so
// the status line doesn't wait for the next regular poll.
const PREVIEW_CHECK_MS = 5_500

type Props = {
  brightness: Polled<BrightnessStatus>
}

// Third screen: day and night brightness and when the night starts and ends.
// The backend keeps the schedule; this screen only changes the settings.
export function SettingsScreen({ brightness }: Props) {
  const { data, failed, setData } = brightness
  // The settings as the user has set them on this screen. Shown instead of
  // the polled ones, so a slider doesn't jump back while a save is on its way.
  const [draft, setDraft] = useState<BrightnessSettings>()
  const [saveFailed, setSaveFailed] = useState(false)

  useEffect(() => {
    if (!draft) return
    const timer = setTimeout(() => {
      sendJson<BrightnessStatus>('PUT', '/api/brightness', draft).then(
        (status) => {
          setData(status)
          setSaveFailed(false)
        },
        (err: unknown) => {
          console.warn('saving brightness failed', err)
          setSaveFailed(true)
        },
      )
    }, SAVE_DELAY_MS)
    // A new change within the delay cancels this save (the newer one wins).
    return () => clearTimeout(timer)
  }, [draft, setData])

  const preview = data?.preview ?? false
  useEffect(() => {
    if (!preview) return
    const timer = setTimeout(() => {
      getJson<BrightnessStatus>('/api/brightness').then(setData, () => {})
    }, PREVIEW_CHECK_MS)
    return () => clearTimeout(timer)
  }, [preview, data, setData])

  const settings = draft ?? (data && settingsOf(data))
  const change = (patch: Partial<BrightnessSettings>) => {
    if (settings) setDraft({ ...settings, ...patch })
  }

  let note = ''
  if (!data) note = failed ? 'Asetuksia ei saatu' : 'Ladataan…'
  else if (saveFailed) note = 'Tallennus epäonnistui, yritä uudelleen'
  else if (!data.hasControl)
    note = 'Kirkkauden säätö ei käytössä (ddcutil puuttuu)'
  else if (data.failed) note = 'Kirkkautta ei voi säätää: näyttö ei vastaa'

  return (
    <div className="settings-screen">
      <Widget className="box-settings" title="Asetukset · näytön kirkkaus">
        {note && <div className="source-note">{note}</div>}
        {settings && (
          <div className="settings">
            <LevelRow
              label="Päivä"
              min={MIN_LEVEL}
              value={settings.dayLevel}
              onChange={(dayLevel) => change({ dayLevel })}
            />
            <LevelRow
              label="Yö"
              min={MIN_NIGHT_LEVEL}
              value={settings.nightLevel}
              onChange={(nightLevel) => change({ nightLevel })}
            />
            <TimeRow
              label="Yö alkaa"
              value={settings.nightStart}
              onChange={(nightStart) => change({ nightStart })}
            />
            <TimeRow
              label="Yö päättyy"
              value={settings.nightEnd}
              onChange={(nightEnd) => change({ nightEnd })}
            />
            {data && <p className="settings-status">{describeStatus(data)}</p>}
            <p className="settings-help">
              Alle 0 %: näytön valo on pienimmillään ja kuvaa tummennetaan
              lisää.
            </p>
          </div>
        )}
      </Widget>
    </div>
  )
}

type RowProps = {
  label: string
  value: number
  onChange: (value: number) => void
}

// A brightness slider. <input type="range"> is the browser's own slider; it
// works with a finger as well as a mouse.
function LevelRow({ label, min, value, onChange }: RowProps & { min: number }) {
  return (
    <label className="settings-row">
      <span className="settings-label">{label}</span>
      <input
        type="range"
        className="settings-slider"
        min={min}
        max={MAX_LEVEL}
        step={LEVEL_STEP}
        value={value}
        onChange={(e) => onChange(Number(e.target.value))}
      />
      <span className="settings-value">{value} %</span>
    </label>
  )
}

// A time with big − and + buttons (half an hour per press).
function TimeRow({ label, value, onChange }: RowProps) {
  return (
    <div className="settings-row">
      <span className="settings-label">{label}</span>
      <div className="settings-stepper">
        <button
          type="button"
          className="settings-button"
          aria-label={`${label} aiemmin`}
          onClick={() => onChange(stepTime(value, -1))}
        >
          −
        </button>
        <span className="settings-time">{formatMinutes(value)}</span>
        <button
          type="button"
          className="settings-button"
          aria-label={`${label} myöhemmin`}
          onClick={() => onChange(stepTime(value, 1))}
        >
          +
        </button>
      </div>
    </div>
  )
}

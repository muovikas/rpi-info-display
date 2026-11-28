import { useCallback, useState } from 'react'
import type { BrightnessStatus } from './api/types.ts'
import { Dimmer } from './components/Dimmer.tsx'
import { HomeScreen } from './components/HomeScreen.tsx'
import { InfoScreen } from './components/InfoScreen.tsx'
import { SettingsScreen } from './components/SettingsScreen.tsx'
import { SkyScreen } from './components/SkyScreen.tsx'
import {
  HomeIcon,
  InfoIcon,
  SettingsIcon,
  SkyIcon,
  TabRail,
  type Tab,
} from './components/TabRail.tsx'
import { useIdleReturn } from './hooks/useIdleReturn.ts'
import { usePolling } from './hooks/usePolling.ts'

const TABS: Tab[] = [
  { id: 'info', label: 'Info', icon: <InfoIcon /> },
  { id: 'home', label: 'Koti', icon: <HomeIcon /> },
  { id: 'sky', label: 'Taivas', icon: <SkyIcon /> },
  { id: 'settings', label: 'Asetukset', icon: <SettingsIcon /> },
]
const HOME_TAB = 'info'
// Other screens return to the info display after this long without a touch.
const IDLE_RETURN_MS = 2 * 60_000
// How often the page asks for the brightness (a cheap local call): the
// night dimmer follows it, and the Settings tab shows it.
const BRIGHTNESS_POLL_MS = 15_000

// For testing: ?tab=home in the address opens that screen directly.
function initialTab(): string {
  const tab = new URLSearchParams(window.location.search).get('tab')
  return TABS.some((t) => t.id === tab) ? (tab as string) : HOME_TAB
}

// The whole 1280x800 display: the tab rail on the left and the selected
// screen next to it. All screens stay mounted (just hidden), so their data
// keeps updating and switching back is instant.
export default function App() {
  const [tab, setTab] = useState(initialTab)
  const goHome = useCallback(() => setTab(HOME_TAB), [])
  useIdleReturn(tab !== HOME_TAB, goHome, IDLE_RETURN_MS)
  // Shared by the night dimmer and the Settings screen.
  const brightness = usePolling<BrightnessStatus>(
    '/api/brightness',
    BRIGHTNESS_POLL_MS,
  )

  return (
    <main className="app">
      <TabRail tabs={TABS} active={tab} onSelect={setTab} />
      <div className="pages">
        <div className="page" hidden={tab !== 'info'}>
          <InfoScreen />
        </div>
        <div className="page" hidden={tab !== 'home'}>
          <HomeScreen />
        </div>
        <div className="page" hidden={tab !== 'sky'}>
          <SkyScreen />
        </div>
        <div className="page" hidden={tab !== 'settings'}>
          <SettingsScreen brightness={brightness} />
        </div>
      </div>
      <Dimmer brightness={brightness} />
    </main>
  )
}

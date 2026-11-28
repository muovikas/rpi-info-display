// Weather helpers: Finnish texts for FMI's SmartSymbol codes and formatting.

import { formatNumber } from './format.ts'

// SmartSymbol -> text. Night symbols are the same code + 100.
// Source of the codes: FMI's SmartSymbol mapping guide (opendata-resources).
const SYMBOL_TEXTS: Record<number, string> = {
  1: 'Selkeää',
  2: 'Enimmäkseen selkeää',
  4: 'Puolipilvistä',
  6: 'Enimmäkseen pilvistä',
  7: 'Pilvistä',
  9: 'Sumua',
  11: 'Tihkusadetta',
  14: 'Jäätävää tihkua',
  17: 'Jäätävää sadetta',
  21: 'Yksittäisiä sadekuuroja',
  24: 'Paikoin sadekuuroja',
  27: 'Sadekuuroja',
  31: 'Ajoittain heikkoa sadetta',
  34: 'Ajoittain heikkoa sadetta',
  37: 'Heikkoa sadetta',
  32: 'Ajoittain sadetta',
  35: 'Ajoittain sadetta',
  38: 'Sadetta',
  33: 'Ajoittain voimakasta sadetta',
  36: 'Ajoittain voimakasta sadetta',
  39: 'Voimakasta sadetta',
  41: 'Heikkoja räntäkuuroja',
  44: 'Heikkoja räntäkuuroja',
  47: 'Heikkoa räntäsadetta',
  42: 'Räntäkuuroja',
  45: 'Räntäkuuroja',
  48: 'Räntäsadetta',
  43: 'Voimakkaita räntäkuuroja',
  46: 'Voimakkaita räntäkuuroja',
  49: 'Voimakasta räntäsadetta',
  51: 'Heikkoja lumikuuroja',
  54: 'Heikkoja lumikuuroja',
  57: 'Heikkoa lumisadetta',
  52: 'Lumikuuroja',
  55: 'Lumikuuroja',
  58: 'Lumisadetta',
  53: 'Voimakkaita lumikuuroja',
  56: 'Voimakkaita lumikuuroja',
  59: 'Runsasta lumisadetta',
  61: 'Raekuuroja',
  64: 'Raekuuroja',
  67: 'Raekuuroja',
  71: 'Yksittäisiä ukkoskuuroja',
  74: 'Paikoin ukkoskuuroja',
  77: 'Ukkoskuuroja',
}

/** "Pilvistä" for 7 and 107 (night). Empty for unknown codes. */
export function symbolText(symbol: number): string {
  return SYMBOL_TEXTS[symbol % 100] ?? ''
}

/** "9,5°" / "−3°" in Finnish number format; never "−0°". */
export function formatTemperature(celsius: number, decimals = 0): string {
  const factor = 10 ** decimals
  const rounded = Math.round(celsius * factor) / factor || 0 // `|| 0` turns -0 into 0
  return `${formatNumber(rounded, decimals)}°`
}

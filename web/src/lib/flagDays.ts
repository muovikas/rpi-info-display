// Finnish official and established flag days.

// Fixed dates: "day.month" -> name
const FIXED_FLAG_DAYS: Record<string, string> = {
  '5.2': 'J. L. Runebergin päivä',
  '28.2': 'Kalevalan päivä, suomalaisen kulttuurin päivä',
  '19.3': 'Minna Canthin päivä, tasa-arvon päivä',
  '9.4': 'Mikael Agricolan päivä, suomen kielen päivä',
  '27.4': 'Kansallinen veteraanipäivä',
  '1.5': 'Vappu, suomalaisen työn päivä',
  '9.5': 'Eurooppa-päivä',
  '12.5': 'J. V. Snellmanin päivä, suomalaisuuden päivä',
  '4.6': 'Puolustusvoimain lippujuhlan päivä',
  '6.7': 'Eino Leinon päivä, runon ja suven päivä',
  '9.8': 'Tove Janssonin päivä, suomalaisen taiteen päivä',
  '1.10': 'Miina Sillanpään päivä, kansalaisvaikuttamisen päivä',
  '10.10': 'Aleksis Kiven päivä, suomalaisen kirjallisuuden päivä',
  '24.10': 'YK:n päivä',
  '6.11': 'Ruotsalaisuuden päivä, Kustaa Aadolfin päivä',
  '20.11': 'Lapsen oikeuksien päivä',
  '6.12': 'Itsenäisyyspäivä',
  '8.12': 'Jean Sibeliuksen päivä, suomalaisen musiikin päivä',
}

/** The n:th Sunday of a month (month: 0 = January). */
export function nthSunday(year: number, month: number, n: number): Date {
  const first = new Date(year, month, 1)
  const firstSunday = 1 + ((7 - first.getDay()) % 7)
  return new Date(year, month, firstSunday + (n - 1) * 7)
}

/** Midsummer Day: the Saturday between 20 and 26 June. */
export function midsummerDay(year: number): Date {
  const june20 = new Date(year, 5, 20)
  return new Date(year, 5, 20 + ((6 - june20.getDay() + 7) % 7))
}

function sameDay(a: Date, b: Date): boolean {
  return (
    a.getFullYear() === b.getFullYear() &&
    a.getMonth() === b.getMonth() &&
    a.getDate() === b.getDate()
  )
}

/** Name of the flag day on date `d`, or null if it isn't one. */
export function flagDayName(d: Date): string | null {
  const fixed = FIXED_FLAG_DAYS[`${d.getDate()}.${d.getMonth() + 1}`]
  if (fixed) return fixed

  const y = d.getFullYear()
  if (sameDay(d, nthSunday(y, 4, 2))) return 'Äitienpäivä'
  if (sameDay(d, nthSunday(y, 4, 3))) return 'Kaatuneitten muistopäivä'
  if (sameDay(d, midsummerDay(y))) return 'Juhannuspäivä, Suomen lipun päivä'
  if (sameDay(d, nthSunday(y, 10, 2))) return 'Isänpäivä'
  return null
}

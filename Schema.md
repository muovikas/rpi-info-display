# Schema
## Display
The display is Waveshare 10.1DP-CAPLCD 
- Link to the product page: https://www.waveshare.com/10.1dp-caplcd.htm
- The Wiki page is: https://www.waveshare.com/wiki/10.1DP-CAPLCD

Key detail:
- 10.1 inch Capacitive Touch Display
- 1280×800
- IPS
- HDMI Interface
Comes with the adapters to mount RPI3b

Panel outside dimensions: 239 mm (width) x 147 mm (height)

LCD dimensions: 217.18 mm x 135.96 mm 

Panel mounting screw hole dimensions:
108.00 mm (width) x 65.00 mm (height)

External power supply 5V 1A

## Processing
RPI3b with 128 GB SD card

## Software
RPI
The Pi boots Raspberry Pi OS and opens Chromium full-screen in kiosk mode, with no address bar and no desktop. Chromium shows one web page, and that page is your info display.

Pi powers on → auto-login → Chromium --kiosk http://localhost/... → your dashboard

Display items:
- Clock
- Date
- Today's Name Day
    - Now: local file `server/namedays.json` (not in git), read from a printed 2024 calendar.
      The list is © Helsingin yliopisto and is revised now and then, so check it against a newer calendar.
    - Licensed alternative: Almanakkatoimisto API https://almanakka.helsinki.fi/fi/nimipaivat/nimipaivarajapinta
      (key needed, free up to 99 users).
- Sunrise and sunset beside the clock (more on the Taivas tab)
- Today's Flag Flying Day if any
    - Calculated in the app (fixed dates + Mother's Day, Midsummer etc.)
- Weather Current + Forecast
    - FMI open data WFS https://en.ilmatieteenlaitos.fi/open-data-manual, read directly in Go (no MetOLib)
    - Temperature and wind: Tampere-Pirkkala (101118), forecast: Tampere (both set in the env file)
    - CC BY 4.0: source shown on screen
- Electricity Price (visual graph)
    - Nord Pool, from Elering API (no key needed), 15 min prices incl. VAT 25,5 %
- Nysse bus stop real-time data for a nearby bus stop
    - Digitransit Routing API (Waltti, GraphQL, free API key): timetable + real time in one query, stops set in the env file
    - (Was ITS Factory Journeys API: no key, but its timetable was down for days in 10/2026)
    - CC BY 4.0: source shown on screen
    - (Digitransit API would need an API key from the Digitransit developer portal)
- Family calendar (Google calendar)
    - Use secret iCal address
- Optional: Yle main headlines scrolling in the bottom
    - Yle RSS feed

Other tabs (touch rail on the left; back to the info display after 2 min):
- Koti: floor plan with room temperature and humidity from the local Home Assistant
- Asetukset: screen brightness for day and night, and when the night starts and ends
    - The backend dims the screen with ddcutil (DDC/CI over HDMI, see the Waveshare wiki)
    - A touch never changes the brightness (brightening it at night was blinding)


## Enclosure

A 3D-printed case designed in code: see `enclosure/README.md`.

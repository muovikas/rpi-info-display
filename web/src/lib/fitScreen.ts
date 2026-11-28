// Scales the fixed 1280x800 screen down to fit a smaller browser window,
// so the whole display is visible while developing on a PC. On the Pi the
// window is exactly 1280x800 and the scale stays 1.
//
// ?rotate=180 in the address turns the page upside down (the wall case
// hangs the panel that way). Rotating here, in the browser's own GPU
// compositing, is much cheaper on the Pi than rotating the whole screen in
// labwc, which made the news ticker stutter. Touches still land right: the
// browser maps them through the CSS transform.

const WIDTH = 1280
const HEIGHT = 800

export function fitScreen(): void {
  const root = document.documentElement.style
  const update = (): void => {
    const scale = Math.min(
      1,
      window.innerWidth / WIDTH,
      window.innerHeight / HEIGHT,
    )
    root.setProperty('--scale', String(scale))
  }
  update()
  window.addEventListener('resize', update)

  // Only 180: a quarter turn would not fit the 1280x800 layout.
  if (new URLSearchParams(window.location.search).get('rotate') === '180') {
    root.setProperty('--rotate', '180deg')
  }
}

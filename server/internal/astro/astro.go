// Package astro calculates the sky over one place: the sun, the moon and the
// naked-eye planets. It uses no network and no libraries, only the published
// formulas of Paul Schlyter ("How to compute planetary positions",
// stjarnhimlen.se/comp/ppcomp.html), accurate to a few arc minutes. That is
// about a minute of rise or set time, more than a wall display needs.
// astro_test.go compares the results with the US Naval Observatory and JPL.
//
// The idea in short: each body follows an ellipse, described by a few numbers
// ("orbital elements") that drift slowly with time. From these we get the
// body's direction seen from Earth, and from that its height above the horizon
// (altitude) and compass direction (azimuth) for our place and time.
//
// Angles are in degrees, except inside the trigonometric helpers below.
package astro

import (
	"math"
	"time"
)

// Site is a place on Earth.
type Site struct {
	Lat float64 // degrees north
	Lon float64 // degrees east
}

func sind(a float64) float64 { return math.Sin(a * math.Pi / 180) }
func cosd(a float64) float64 { return math.Cos(a * math.Pi / 180) }
func tand(a float64) float64 { return math.Tan(a * math.Pi / 180) }
func asind(x float64) float64 {
	return math.Asin(x) * 180 / math.Pi
}
func atan2d(y, x float64) float64 { return math.Atan2(y, x) * 180 / math.Pi }

// rev puts an angle in the range 0..360.
func rev(a float64) float64 {
	a = math.Mod(a, 360)
	if a < 0 {
		a += 360
	}
	return a
}

// ttMinusUT is how far atomic-based time (which the planets follow) is ahead
// of clock time (which follows the Earth's rotation). It changes by less than
// a second a year, which moves even the moon by less than a thousandth of a degree.
const ttMinusUT = 69 * time.Second

// dayNumber is Schlyter's time scale: days since the start of 31.12.1999.
func dayNumber(t time.Time) float64 {
	return t.Add(ttMinusUT).Sub(time.Date(1999, 12, 31, 0, 0, 0, 0, time.UTC)).Hours() / 24
}

// elements describe one orbit. Each is a value at d = 0 and its change per day.
type elements struct {
	n0, n1 float64 // longitude of the ascending node
	i0, i1 float64 // inclination
	w0, w1 float64 // argument of perihelion
	a      float64 // size of the ellipse, in AU (Earth radii for the moon)
	e0, e1 float64 // eccentricity
	m0, m1 float64 // mean anomaly: where on the orbit it is, as an even angle
}

// Schlyter's table, for the equinox of the date.
var (
	moonOrbit = elements{125.1228, -0.0529538083, 5.1454, 0, 318.0634, 0.1643573223, 60.2666, 0.054900, 0, 115.3654, 13.0649929509}
	mercury   = elements{48.3313, 3.24587e-5, 7.0047, 5.00e-8, 29.1241, 1.01444e-5, 0.387098, 0.205635, 5.59e-10, 168.6562, 4.0923344368}
	venus     = elements{76.6799, 2.46590e-5, 3.3946, 2.75e-8, 54.8910, 1.38374e-5, 0.723330, 0.006773, -1.302e-9, 48.0052, 1.6021302244}
	mars      = elements{49.5574, 2.11081e-5, 1.8497, -1.78e-8, 286.5016, 2.92961e-5, 1.523688, 0.093405, 2.516e-9, 18.6021, 0.5240207766}
	jupiter   = elements{100.4542, 2.76854e-5, 1.3030, -1.557e-7, 273.8777, 1.64505e-5, 5.20256, 0.048498, 4.469e-9, 19.8950, 0.0830853001}
	saturn    = elements{113.6634, 2.38980e-5, 2.4886, -1.081e-7, 339.3939, 2.97661e-5, 9.55475, 0.055546, -9.499e-9, 316.9670, 0.0334442282}
)

func (o elements) meanAnomaly(d float64) float64 { return rev(o.m0 + o.m1*d) }

// vector is a position along three axes. Here: ecliptic (the plane of the
// Earth's orbit), x towards the spring equinox, centred as the caller says.
type vector struct{ x, y, z float64 }

// position solves the ellipse: where the body is at day d, relative to the
// body it orbits, as ecliptic longitude and latitude and distance.
func (o elements) position(d float64) (lon, lat, r float64) {
	n, i, w, e := o.n0+o.n1*d, o.i0+o.i1*d, o.w0+o.w1*d, o.e0+o.e1*d
	m := o.meanAnomaly(d)

	// Kepler's equation has no direct solution, so it is improved in steps.
	ea := m + (180/math.Pi)*e*sind(m)*(1+e*cosd(m))
	for range 5 {
		ea -= (ea - (180/math.Pi)*e*sind(ea) - m) / (1 - e*cosd(ea))
	}
	xv := o.a * (cosd(ea) - e)
	yv := o.a * math.Sqrt(1-e*e) * sind(ea)
	v := atan2d(yv, xv)
	r = math.Hypot(xv, yv)

	x := r * (cosd(n)*cosd(v+w) - sind(n)*sind(v+w)*cosd(i))
	y := r * (sind(n)*cosd(v+w) + cosd(n)*sind(v+w)*cosd(i))
	z := r * sind(v+w) * sind(i)
	return rev(atan2d(y, x)), atan2d(z, math.Hypot(x, y)), r
}

func fromSpherical(lon, lat, r float64) vector {
	return vector{r * cosd(lon) * cosd(lat), r * sind(lon) * cosd(lat), r * sind(lat)}
}

// sunPosition is the sun's direction and distance (AU) seen from Earth, with
// the Earth's slightly elliptical orbit expressed as the sun's own.
func sunPosition(d float64) (lon, r float64) {
	w := 282.9404 + 4.70935e-5*d
	e := 0.016709 - 1.151e-9*d
	m := rev(356.0470 + 0.9856002585*d)
	ea := m + (180/math.Pi)*e*sind(m)*(1+e*cosd(m))
	xv := cosd(ea) - e
	yv := math.Sqrt(1-e*e) * sind(ea)
	return rev(atan2d(yv, xv) + w), math.Hypot(xv, yv)
}

// sunMean returns the sun's mean anomaly and mean longitude, used by the
// moon's corrections and by sidereal time.
func sunMean(d float64) (m, l float64) {
	m = rev(356.0470 + 0.9856002585*d)
	return m, rev(m + 282.9404 + 4.70935e-5*d)
}

// moonPosition is the moon seen from the Earth's centre: ecliptic longitude
// and latitude, and distance in Earth radii. The ellipse alone is off by up to
// a degree or so, because the sun pulls on the moon; the sums correct that.
func moonPosition(d float64) (lon, lat, r float64) {
	lon, lat, r = moonOrbit.position(d)

	ms, ls := sunMean(d)
	mm := moonOrbit.meanAnomaly(d)
	nm := moonOrbit.n0 + moonOrbit.n1*d
	lm := mm + (moonOrbit.w0 + moonOrbit.w1*d) + nm
	dd := lm - ls // elongation
	f := lm - nm  // argument of latitude

	lon += -1.274*sind(mm-2*dd) + 0.658*sind(2*dd) - 0.186*sind(ms) -
		0.059*sind(2*mm-2*dd) - 0.057*sind(mm-2*dd+ms) + 0.053*sind(mm+2*dd) +
		0.046*sind(2*dd-ms) + 0.041*sind(mm-ms) - 0.035*sind(dd) -
		0.031*sind(mm+ms) - 0.015*sind(2*f-2*dd) + 0.011*sind(mm-4*dd)
	lat += -0.173*sind(f-2*dd) - 0.055*sind(mm-f-2*dd) - 0.046*sind(mm+f-2*dd) +
		0.033*sind(f+2*dd) + 0.017*sind(2*mm+f)
	r += -0.58*cosd(mm-2*dd) - 0.46*cosd(2*dd)
	return rev(lon), lat, r
}

// planetVector is a planet seen from the Earth's centre. The sum for Jupiter
// and Saturn corrects how the two pull on each other.
func planetVector(o elements, d float64) vector {
	lon, lat, r := o.position(d)
	mj, ms := jupiter.meanAnomaly(d), saturn.meanAnomaly(d)
	switch o {
	case jupiter:
		lon += -0.332*sind(2*mj-5*ms-67.6) - 0.056*sind(2*mj-2*ms+21) +
			0.042*sind(3*mj-5*ms+21) - 0.036*sind(mj-2*ms) + 0.022*cosd(mj-ms) +
			0.023*sind(2*mj-3*ms+52) - 0.016*sind(mj-5*ms-69)
	case saturn:
		lon += 0.812*sind(2*mj-5*ms-67.6) - 0.229*cosd(2*mj-4*ms-2) +
			0.119*sind(mj-2*ms-3) + 0.046*sind(2*mj-6*ms-69) + 0.014*sind(mj-3*ms+32)
		lat += -0.020*cosd(2*mj-4*ms-2) + 0.018*sind(2*mj-6*ms-49)
	}
	p := fromSpherical(lon, lat, r)

	// Seen from Earth: add the sun's direction from us.
	sl, sr := sunPosition(d)
	s := fromSpherical(sl, 0, sr)
	return vector{p.x + s.x, p.y + s.y, p.z + s.z}
}

// equatorial turns ecliptic axes into the sky's own: right ascension and
// declination, like longitude and latitude projected on the sky. ecl is the
// tilt of the Earth's axis.
func equatorial(v vector, d float64) (ra, dec float64) {
	ecl := 23.4393 - 3.563e-7*d
	y := v.y*cosd(ecl) - v.z*sind(ecl)
	z := v.y*sind(ecl) + v.z*cosd(ecl)
	return rev(atan2d(y, v.x)), atan2d(z, math.Hypot(v.x, y))
}

// hourAngle is how far west of the meridian (due south) a sky position is:
// the Earth's rotation is what makes everything rise and set.
func hourAngle(t time.Time, s Site, ra float64) float64 {
	jd := float64(t.UnixMilli())/86400000 + 2440587.5
	sidereal := 280.46061837 + 360.98564736629*(jd-2451545)
	return rev(sidereal + s.Lon - ra)
}

// horizontal is a sky position seen from the place: altitude above the
// horizon and azimuth clockwise from north. Without bending by the air.
func horizontal(ra, dec float64, t time.Time, s Site) (alt, az float64) {
	h := hourAngle(t, s, ra)
	alt = asind(sind(s.Lat)*sind(dec) + cosd(s.Lat)*cosd(dec)*cosd(h))
	az = rev(atan2d(sind(h), cosd(h)*sind(s.Lat)-tand(dec)*cosd(s.Lat)) + 180)
	return alt, az
}

// SunAltAz is the sun seen from the place.
func SunAltAz(t time.Time, s Site) (alt, az float64) {
	d := dayNumber(t)
	lon, r := sunPosition(d)
	ra, dec := equatorial(fromSpherical(lon, 0, r), d)
	return horizontal(ra, dec, t, s)
}

// MoonAltAz is the moon seen from the place. It is so close that its direction
// from us differs from that from the Earth's centre (parallax): up to a degree,
// which is ten times the accuracy of the rest and shifts moonrise by minutes.
func MoonAltAz(t time.Time, s Site) (alt, az float64) {
	d := dayNumber(t)
	lon, lat, r := moonPosition(d)
	ra, dec := equatorial(fromSpherical(lon, lat, r), d)

	parallax := asind(1 / r)
	geocentricLat := s.Lat - 0.1924*sind(2*s.Lat)
	rho := 0.99833 + 0.00167*cosd(2*s.Lat)
	h := hourAngle(t, s, ra)
	g := atan2d(tand(geocentricLat), cosd(h))
	ra -= parallax * rho * cosd(geocentricLat) * sind(h) / cosd(dec)
	dec -= parallax * rho * sind(geocentricLat) * sind(g-dec) / sind(g)
	return horizontal(ra, dec, t, s)
}

// planetAltAz is a planet seen from the place. Planets are too far for parallax.
func planetAltAz(o elements, t time.Time, s Site) (alt, az float64) {
	d := dayNumber(t)
	ra, dec := equatorial(planetVector(o, d), d)
	return horizontal(ra, dec, t, s)
}

// moonPhaseAngle is the moon's ecliptic angle ahead of the sun: 0 new moon,
// 90 first quarter, 180 full, 270 last quarter.
func moonPhaseAngle(t time.Time) float64 {
	d := dayNumber(t)
	moon, _, _ := moonPosition(d)
	sun, _ := sunPosition(d)
	return rev(moon - sun)
}

// moonIllumination is the lit part of the disc, 0..1.
func moonIllumination(t time.Time) float64 {
	d := dayNumber(t)
	moonLon, moonLat, _ := moonPosition(d)
	sunLon, _ := sunPosition(d)
	// Angle between the sun and the moon on the sky; the small correction for
	// the sun not being infinitely far away is about 0.3 %, so it is left out.
	return (1 - cosd(moonLat)*cosd(moonLon-sunLon)) / 2
}

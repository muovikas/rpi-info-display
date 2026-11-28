package aurora

import (
	"strings"
	"testing"
	"time"
)

const sample = `[
 {"time_tag":"2026-11-03T15:00:00","kp":2.67,"observed":"observed","noaa_scale":null},
 {"time_tag":"2026-11-03T18:00:00","kp":1.67,"observed":"estimated","noaa_scale":null},
 {"time_tag":"2026-11-03T21:00:00","kp":3.33,"observed":"predicted","noaa_scale":null},
 {"time_tag":"2026-11-04T12:00:00","kp":4.33,"observed":"predicted","noaa_scale":"G1"},
 {"time_tag":"2026-11-04T18:00:00","kp":6.00,"observed":"predicted","noaa_scale":"G2"},
 {"time_tag":"2026-11-05T00:00:00","kp":8.00,"observed":"predicted","noaa_scale":"G4"}
]`

func TestParse(t *testing.T) {
	now := time.Date(2026, 11, 3, 19, 30, 0, 0, time.UTC)
	got, err := parse(strings.NewReader(sample), now)
	if err != nil {
		t.Fatal(err)
	}
	// Now is the 18:00 row. The next 24 hours end at 19:30 tomorrow, so the 6.0
	// counts but the 8.0 the night after doesn't, nor the 2.67 before now.
	want := Summary{Kp: 1.67, MaxKp: 6, Chance: Likely}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestParseErrors(t *testing.T) {
	now := time.Date(2026, 11, 3, 19, 30, 0, 0, time.UTC)
	for name, body := range map[string]string{
		"not JSON":      "oops",
		"bad time":      `[{"time_tag":"yesterday","kp":1}]`,
		"no value now":  `[{"time_tag":"2020-01-01T00:00:00","kp":1}]`,
		"empty":         `[]`,
		"old row style": `[["time_tag","kp"],["2026-11-03 18:00:00","1.67"]]`,
	} {
		if _, err := parse(strings.NewReader(body), now); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestChance(t *testing.T) {
	for kp, want := range map[float64]string{0: Unlikely, 3.67: Unlikely, 4: Possible, 4.67: Possible, 5: Likely, 9: Likely} {
		if got := chance(kp); got != want {
			t.Errorf("Kp %.2f: %s, want %s", kp, got, want)
		}
	}
}

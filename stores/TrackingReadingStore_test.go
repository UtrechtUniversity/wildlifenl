package stores

import (
	"strings"
	"testing"
	"time"

	"github.com/paulmach/orb"
)

func TestBoundFilterWritesWholeNumbersAsFloats(t *testing.T) {
	got := boundFilter(orb.Bound{Min: orb.Point{-180, -90}, Max: orb.Point{0, 90}})
	want := `r.longitude >= -180.0 and r.longitude <= 0.0 and r.latitude >= -90.0 and r.latitude <= 90.0)`
	if !strings.Contains(got, want) {
		t.Errorf("got %s\nwant it to contain %s", got, want)
	}
}

func TestTimespanWithinQuery(t *testing.T) {
	start := time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)
	end := start.Add(time.Hour)
	bound := orb.Bound{Min: orb.Point{-1.25, 50.000000000000007}, Max: orb.Point{0.0000001, 51.5}}

	// The order matters: the location can only be compared after the pivot.
	want := []string{
		`from(bucket: "humans")`,
		`|> range(start: 2025-01-02T03:04:05Z, stop: 2025-01-02T04:04:05Z)`,
		`|> filter(fn: (r) => r._measurement == "human")`,
		`|> pivot(rowKey: ["_time"], columnKey: ["_field"], valueColumn: "_value")`,
		`|> filter(fn: (r) => r.longitude >= -1.25 and r.longitude <= 0.0000001 and r.latitude >= 50.00000000000001 and r.latitude <= 51.5)`,
	}
	got := make([]string, 0)
	for line := range strings.Lines(timespanWithinQuery(start, end, bound)) {
		if line = strings.TrimSpace(line); line != "" {
			got = append(got, line)
		}
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got query:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

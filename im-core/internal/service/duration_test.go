package service

import (
	"math"
	"testing"
)

func TestParseDurationToSeconds(t *testing.T) {
	const eps = 1e-9

	cases := []struct {
		name    string
		raw     string
		want    float64
		wantOK  bool
	}{
		// Bare number means minutes.
		{name: "bare number is minutes", raw: "10", want: 600, wantOK: true},
		{name: "bare decimal minutes", raw: "1.5", want: 90, wantOK: true},
		{name: "bare zero", raw: "0", want: 0, wantOK: true},

		// Single tokens.
		{name: "seconds only", raw: "45s", want: 45, wantOK: true},
		{name: "minutes only", raw: "2m", want: 120, wantOK: true},
		{name: "hours only", raw: "1h", want: 3600, wantOK: true},
		{name: "decimal minutes token", raw: "1.5m", want: 90, wantOK: true},

		// Multi-token.
		{name: "minutes and seconds", raw: "1m 15s", want: 75, wantOK: true},
		{name: "hours and minutes", raw: "2h 3m", want: 7380, wantOK: true},
		{name: "h m s", raw: "1h 2m 3s", want: 3723, wantOK: true},
		{name: "no space between tokens", raw: "1m15s", want: 75, wantOK: true},
		{name: "uppercase units", raw: "1H 30M", want: 5400, wantOK: true},

		// Whitespace handling.
		{name: "leading/trailing spaces", raw: "  45s  ", want: 45, wantOK: true},

		// Junk / unparseable.
		{name: "empty string", raw: "", want: 0, wantOK: false},
		{name: "only spaces", raw: "   ", want: 0, wantOK: false},
		{name: "pure junk", raw: "abc", want: 0, wantOK: false},
		{name: "number with junk suffix", raw: "5x", want: 0, wantOK: false},
		{name: "unit without number", raw: "m", want: 0, wantOK: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := parseDurationToSeconds(tc.raw)
			if ok != tc.wantOK {
				t.Fatalf("parseDurationToSeconds(%q) ok = %v, want %v", tc.raw, ok, tc.wantOK)
			}
			if ok && math.Abs(got-tc.want) > eps {
				t.Fatalf("parseDurationToSeconds(%q) = %v, want %v", tc.raw, got, tc.want)
			}
		})
	}
}

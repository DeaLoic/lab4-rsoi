package gateway

import (
	"testing"
	"time"
)

func TestRentalDays(t *testing.T) {
	from := time.Date(2021, 10, 8, 0, 0, 0, 0, time.UTC)
	cases := []struct {
		name string
		to   time.Time
		want int
	}{
		{"three full days", time.Date(2021, 10, 11, 0, 0, 0, 0, time.UTC), 3},
		{"same day", from, 0},
		{"one day", time.Date(2021, 10, 9, 0, 0, 0, 0, time.UTC), 1},
		{"inverted range", time.Date(2021, 10, 1, 0, 0, 0, 0, time.UTC), -7},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := rentalDays(from, tc.to); got != tc.want {
				t.Fatalf("rentalDays = %d, want %d", got, tc.want)
			}
		})
	}
}

package main

import (
	"testing"
	"time"

	"snippetbox.shokuya.net/internal/assert"
)

func TestHumanDate(t *testing.T) {
	tests := []struct {
		name string
		tm   time.Time
		want string
	}{
		{
			name: "UTC",
			tm:   time.Date(2026, 6, 5, 11, 30, 0, 0, time.UTC),
			want: "05 Jun 2026 at 11:30",
		},
		{
			name: "Empty",
			tm:   time.Time{},
			want: "",
		},
		{
			name: "CET",
			tm:   time.Date(2026, 6, 5, 11, 30, 0, 0, time.FixedZone("CET", 1*60*60)),
			want: "05 Jun 2026 at 10:30",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			hd := humanDate(test.tm)
			assert.Equal(t, hd, test.want)
		})
	}

}

package main

import (
	"testing"
	"time"
)

func TestNextDailyRun(t *testing.T) {
	for _, test := range []struct {
		name string
		now  time.Time
		want time.Time
	}{
		{
			name: "later today",
			now:  time.Date(2026, time.December, 7, 3, 30, 0, 0, time.UTC),
			want: time.Date(2026, time.December, 7, 4, 0, 0, 0, time.UTC),
		},
		{
			name: "tomorrow after scheduled hour",
			now:  time.Date(2026, time.December, 7, 4, 1, 0, 0, time.UTC),
			want: time.Date(2026, time.December, 8, 4, 0, 0, 0, time.UTC),
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := nextDailyRun(test.now, 4); !got.Equal(test.want) {
				t.Fatalf("nextDailyRun() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestWorkerConfigValidation(t *testing.T) {
	valid := workerConfig{lookbackDays: 30, limit: 1000, hourUTC: 4}
	if err := validateWorkerConfig(valid); err != nil {
		t.Fatalf("valid config error = %v", err)
	}
	for _, invalid := range []workerConfig{
		{lookbackDays: 0, limit: 1000, hourUTC: 4},
		{lookbackDays: 30, limit: 5001, hourUTC: 4},
		{lookbackDays: 30, limit: 1000, hourUTC: 24},
	} {
		if err := validateWorkerConfig(invalid); err == nil {
			t.Fatalf("validateWorkerConfig(%+v) did not return an error", invalid)
		}
	}
}

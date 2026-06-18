package service

import (
	"testing"
	"time"
)

func TestCalculateAge(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name     string
		dob      time.Time
		wantAge  int
	}{
		{
			name:    "birthday already passed this year",
			// Born exactly 30 years ago, one day before today
			dob:     time.Date(now.Year()-30, now.Month(), now.Day()-1, 0, 0, 0, 0, time.UTC),
			wantAge: 30,
		},
		{
			name:    "birthday is today",
			dob:     time.Date(now.Year()-25, now.Month(), now.Day(), 0, 0, 0, 0, time.UTC),
			wantAge: 25,
		},
		{
			name:    "birthday not yet this year",
			// Born 20 years ago but birthday is tomorrow — still 19
			dob:     time.Date(now.Year()-20, now.Month(), now.Day()+1, 0, 0, 0, 0, time.UTC),
			wantAge: 19,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CalculateAge(tt.dob)
			if got != tt.wantAge {
				t.Errorf("CalculateAge(%v) = %d, want %d", tt.dob, got, tt.wantAge)
			}
		})
	}
}

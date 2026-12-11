package usergame

import (
	"errors"
	"testing"
	"time"

	"kurohelperservice"
)

func TestValidateCompletionDate(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.FixedZone("Taipei", 8*60*60))
	tomorrow := now.AddDate(0, 0, 1)
	future := tomorrow.Add(time.Nanosecond)
	for _, tc := range []struct {
		name string
		date *time.Time
		err  error
	}{
		{"omitted", nil, nil}, {"today", &now, nil}, {"boundary", &tomorrow, nil},
		{"too late", &future, kurohelperservice.ErrDateExceedsTomorrow},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := ValidateCompletionDate(tc.date, now); !errors.Is(err, tc.err) {
				t.Fatalf("got %v, want %v", err, tc.err)
			}
		})
	}
}

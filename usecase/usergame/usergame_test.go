package usergame

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"kurohelperservice"
	"kurohelperservice/provider/erogs"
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

func TestFindGame(t *testing.T) {
	providerErr := errors.New("provider unavailable")
	for _, tc := range []struct {
		name, keyword string
		game          *erogs.Game
		providerErr   error
		wantErr       error
		wantID        int
	}{
		{name: "ID", keyword: "e123", game: &erogs.Game{ID: 123}, wantID: 123},
		{name: "keyword", keyword: "遊戲", game: &erogs.Game{ID: 123}},
		{name: "no result", keyword: "missing", wantErr: kurohelperservice.ErrSearchNoContent},
		{name: "ID error", keyword: "e123", wantID: 123, providerErr: providerErr, wantErr: providerErr},
		{name: "keyword error", keyword: "遊戲", providerErr: providerErr, wantErr: providerErr},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			game, err := findGame(tc.keyword,
				func(id int) (*erogs.Game, error) {
					calls++
					if tc.wantID == 0 || id != tc.wantID {
						t.Fatalf("unexpected ID lookup: %d", id)
					}
					return tc.game, tc.providerErr
				},
				func(keywords []string) (*erogs.Game, error) {
					calls++
					if tc.wantID != 0 || !reflect.DeepEqual(keywords, []string{tc.keyword, "translated"}) {
						t.Fatalf("unexpected keyword lookup: %v", keywords)
					}
					return tc.game, tc.providerErr
				}, func(string) string { return "translated" })
			if calls != 1 || !errors.Is(err, tc.wantErr) || game != tc.game {
				t.Fatalf("got game=%v err=%v calls=%d", game, err, calls)
			}
		})
	}
}

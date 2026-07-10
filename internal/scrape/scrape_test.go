package scrape

import (
	"testing"
	"time"

	"github.com/elricco/nightbot-scrape-go/internal/nightbot"
)

func TestCollectNewSongsDedup(t *testing.T) {
	now := time.Now()
	q := nightbot.RawQueue{
		Queue: []nightbot.RawItem{
			{Track: &nightbot.RawTrack{ProviderID: "a", Title: "A"}},
			{Track: &nightbot.RawTrack{ProviderID: "b", Title: "B"}},
		},
	}
	known := map[string]bool{"a": true}

	fresh := CollectNewSongs(q, known, now)
	if len(fresh) != 1 || fresh[0].TrackID != "b" {
		t.Fatalf("got %+v, want only b", fresh)
	}
	if !known["b"] {
		t.Errorf("known not updated with b")
	}
	// Zweiter Aufruf: nichts Neues.
	if again := CollectNewSongs(q, known, now); len(again) != 0 {
		t.Errorf("expected no new songs, got %+v", again)
	}
}

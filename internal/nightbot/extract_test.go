package nightbot

import (
	"testing"
	"time"
)

func TestExtractSongs(t *testing.T) {
	now := time.Date(2026, 7, 10, 0, 0, 0, 0, time.UTC)
	q := RawQueue{
		CurrentSong: &RawItem{
			Track: &RawTrack{ProviderID: "cur", Title: "Current", URL: "u0", Duration: 100, Provider: "youtube"},
			User:  &RawUser{DisplayName: "Alice"},
		},
		Queue: []RawItem{
			{Track: &RawTrack{ProviderID: "a", Title: "A"}, User: &RawUser{Name: "bob"}},
			{Track: nil}, // muss übersprungen werden
			{Track: &RawTrack{ProviderID: ""}}, // leere providerId -> übersprungen
		},
	}
	songs := ExtractSongs(q, now)
	if len(songs) != 2 {
		t.Fatalf("got %d songs, want 2", len(songs))
	}
	if songs[0].TrackID != "cur" || songs[0].Requester != "Alice" {
		t.Errorf("current song mapped wrong: %+v", songs[0])
	}
	if songs[1].TrackID != "a" || songs[1].Requester != "bob" {
		t.Errorf("queue item mapped wrong: %+v", songs[1])
	}
	if songs[0].FirstSeenAt != "2026-07-10T00:00:00Z" {
		t.Errorf("FirstSeenAt = %q", songs[0].FirstSeenAt)
	}
}

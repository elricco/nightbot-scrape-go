package csv

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/elricco/nightbot-scrape-go/internal/nightbot"
)

func TestEscapeField(t *testing.T) {
	cases := map[string]string{
		"plain":       "plain",
		"a,b":         `"a,b"`,
		`he said "x"`: `"he said ""x"""`,
		"line\nbreak": "\"line\nbreak\"",
	}
	for in, want := range cases {
		if got := escapeField(in); got != want {
			t.Errorf("escapeField(%q) = %q; want %q", in, got, want)
		}
	}
}

func TestAppendAndReadRoundtrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "out.csv")

	s := nightbot.Song{TrackID: "id1", Title: "Song, One", URL: "u", Requester: "Al", DurationSeconds: 42, Provider: "youtube", FirstSeenAt: "2026-07-10T00:00:00Z"}
	if err := AppendSong(path, s); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if data[0] != 0xEF || data[1] != 0xBB || data[2] != 0xBF {
		t.Errorf("file does not start with UTF-8 BOM")
	}
	text := string(data)
	if !strings.Contains(text, "track_id,title,url,requester,duration_seconds,provider,first_seen_at") {
		t.Errorf("header missing: %q", text)
	}
	if !strings.Contains(text, `"Song, One"`) {
		t.Errorf("field not escaped: %q", text)
	}

	known, err := ReadKnownTrackIDs(path)
	if err != nil {
		t.Fatal(err)
	}
	if !known["id1"] || len(known) != 1 {
		t.Errorf("ReadKnownTrackIDs = %v; want {id1}", known)
	}
}

func TestReadKnownMissingFile(t *testing.T) {
	known, err := ReadKnownTrackIDs(filepath.Join(t.TempDir(), "nope.csv"))
	if err != nil {
		t.Fatal(err)
	}
	if len(known) != 0 {
		t.Errorf("expected empty set, got %v", known)
	}
}

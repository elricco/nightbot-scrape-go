package scrape

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/elricco/nightbot-scrape-go/internal/nightbot"
)

// TestRunOnceEndToEnd übt den gesamten Pfad: FetchQueue (HTTP) → CollectNewSongs
// → AppendSong → CSV auf Platte, inkl. Dedup über zwei Läufe.
func TestRunOnceEndToEnd(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Nightbot-Channel") != "chan123" {
			t.Errorf("missing/invalid Nightbot-Channel header: %q", r.Header.Get("Nightbot-Channel"))
		}
		w.Write([]byte(`{
			"_currentSong":{"track":{"providerId":"cur","title":"Now Playing","url":"http://y/cur","duration":180,"provider":"youtube"},"user":{"displayName":"Alice"}},
			"queue":[{"track":{"providerId":"n1","title":"Next, One","url":"http://y/n1","duration":200,"provider":"youtube"},"user":{"name":"bob"}}]
		}`))
	}))
	defer srv.Close()
	old := nightbot.BaseURL
	nightbot.BaseURL = srv.URL
	defer func() { nightbot.BaseURL = old }()

	path := filepath.Join(t.TempDir(), "out.csv")

	if err := RunOnce("chan123", path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if data[0] != 0xEF || data[1] != 0xBB || data[2] != 0xBF {
		t.Errorf("CSV does not start with UTF-8 BOM")
	}
	text := string(data)
	if !strings.Contains(text, "track_id,title,url,requester,duration_seconds,provider,first_seen_at") {
		t.Errorf("header missing:\n%s", text)
	}
	if !strings.Contains(text, "cur,Now Playing,http://y/cur,Alice,180,youtube,") {
		t.Errorf("current song row missing/wrong:\n%s", text)
	}
	if !strings.Contains(text, `n1,"Next, One",http://y/n1,bob,200,youtube,`) {
		t.Errorf("queued song row missing or comma not escaped:\n%s", text)
	}

	// Zweiter Lauf: gleiche Queue -> keine Duplikate.
	if err := RunOnce("chan123", path); err != nil {
		t.Fatal(err)
	}
	data2, _ := os.ReadFile(path)
	if strings.Count(string(data2), "\n") != strings.Count(text, "\n") {
		t.Errorf("second run added duplicate rows:\nfirst:\n%s\nsecond:\n%s", text, string(data2))
	}
}

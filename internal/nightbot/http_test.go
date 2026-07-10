package nightbot

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestResolveChannelID(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/1/channels/t/foo" {
			w.Write([]byte(`{"channel":{"_id":"chan123"}}`))
			return
		}
		w.WriteHeader(404)
	}))
	defer srv.Close()
	old := BaseURL
	BaseURL = srv.URL
	defer func() { BaseURL = old }()

	id, err := ResolveChannelID("t", "foo")
	if err != nil {
		t.Fatal(err)
	}
	if id != "chan123" {
		t.Errorf("got %q, want chan123", id)
	}

	if _, err := ResolveChannelID("t", "missing"); err == nil {
		t.Error("expected error for 404, got nil")
	}
}

func TestFetchQueueRateLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Nightbot-Channel") != "chan123" {
			t.Errorf("missing Nightbot-Channel header")
		}
		w.WriteHeader(429)
	}))
	defer srv.Close()
	old := BaseURL
	BaseURL = srv.URL
	defer func() { BaseURL = old }()

	_, err := FetchQueue("chan123")
	var rle *RateLimitError
	if !errors.As(err, &rle) {
		t.Errorf("expected *RateLimitError, got %v", err)
	}
}

func TestFetchQueueOK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"_currentSong":{"track":{"providerId":"x","title":"T"}},"queue":[]}`))
	}))
	defer srv.Close()
	old := BaseURL
	BaseURL = srv.URL
	defer func() { BaseURL = old }()

	q, err := FetchQueue("chan123")
	if err != nil {
		t.Fatal(err)
	}
	if q.CurrentSong == nil || q.CurrentSong.Track.ProviderID != "x" {
		t.Errorf("queue decoded wrong: %+v", q)
	}
}

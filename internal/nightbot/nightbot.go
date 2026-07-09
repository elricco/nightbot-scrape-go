package nightbot

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

var hostRe = regexp.MustCompile(`(?i)^https?://[^/]+/(.*)$`)

// ParsePublicURL extrahiert provider + username aus einer öffentlichen
// Nightbot-Queue-URL wie https://nightbot.tv/t/<username>/song_requests.
// provider ist das erste Pfadsegment (z. B. "t"); es wird NICHT normalisiert,
// weil der channels-Endpunkt es verbatim als /1/channels/{provider}/{username}
// akzeptiert.
func ParsePublicURL(input string) (provider, username string, err error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return "", "", fmt.Errorf("empty URL")
	}
	path := trimmed
	if m := hostRe.FindStringSubmatch(trimmed); m != nil {
		path = m[1]
	}
	segments := []string{}
	for _, s := range strings.Split(path, "/") {
		if s != "" {
			segments = append(segments, s)
		}
	}
	if len(segments) < 2 || segments[0] == "" || segments[1] == "" {
		return "", "", fmt.Errorf(
			"invalid Nightbot queue URL: %q. Expected e.g. https://nightbot.tv/t/<username>/song_requests",
			input,
		)
	}
	return segments[0], segments[1], nil
}

func mapItem(it *RawItem, nowIso string) *Song {
	if it == nil || it.Track == nil || it.Track.ProviderID == "" {
		return nil
	}
	requester := ""
	if it.User != nil {
		if it.User.DisplayName != "" {
			requester = it.User.DisplayName
		} else {
			requester = it.User.Name
		}
	}
	return &Song{
		TrackID:         it.Track.ProviderID,
		Title:           it.Track.Title,
		URL:             it.Track.URL,
		Requester:       requester,
		DurationSeconds: it.Track.Duration,
		Provider:        it.Track.Provider,
		FirstSeenAt:     nowIso,
	}
}

// ExtractSongs mappt _currentSong gefolgt von queue zu Songs und überspringt
// Items ohne track.providerId. FirstSeenAt wird auf now (RFC3339, UTC) gesetzt.
func ExtractSongs(q RawQueue, now time.Time) []Song {
	nowIso := now.UTC().Format(time.RFC3339)
	items := make([]*RawItem, 0, len(q.Queue)+1)
	if q.CurrentSong != nil {
		items = append(items, q.CurrentSong)
	}
	for i := range q.Queue {
		items = append(items, &q.Queue[i])
	}
	songs := make([]Song, 0, len(items))
	for _, it := range items {
		if s := mapItem(it, nowIso); s != nil {
			songs = append(songs, *s)
		}
	}
	return songs
}

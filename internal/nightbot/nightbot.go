package nightbot

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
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

// BaseURL ist die Nightbot-API-Basis; in Tests überschreibbar.
var BaseURL = "https://api.nightbot.tv"

var httpClient = &http.Client{Timeout: 30 * time.Second}

// RateLimitError signalisiert eine 429-Antwort, damit der Poll-Loop backoffen kann.
type RateLimitError struct{}

func (e *RateLimitError) Error() string { return "rate limited" }

func checkQueueResponse(resp *http.Response) error {
	if resp.StatusCode == 429 {
		return &RateLimitError{}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("queue request failed: %d %s", resp.StatusCode, resp.Status)
	}
	return nil
}

// ResolveChannelID löst provider/username über den öffentlichen channels-Endpunkt
// zur Channel-ID auf. 404 → "channel not found".
func ResolveChannelID(provider, username string) (string, error) {
	u := fmt.Sprintf("%s/1/channels/%s/%s", BaseURL, url.PathEscape(provider), url.PathEscape(username))
	resp, err := httpClient.Get(u)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 404 {
		return "", fmt.Errorf("channel not found: %s/%s", provider, username)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("channel lookup failed: %d %s", resp.StatusCode, resp.Status)
	}
	var data struct {
		Channel struct {
			ID string `json:"_id"`
		} `json:"channel"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return "", err
	}
	if data.Channel.ID == "" {
		return "", fmt.Errorf("channel lookup returned no id for %s/%s", provider, username)
	}
	return data.Channel.ID, nil
}

// FetchQueue ruft die öffentliche Queue mit dem Header Nightbot-Channel ab.
func FetchQueue(channelID string) (RawQueue, error) {
	req, err := http.NewRequest(http.MethodGet, BaseURL+"/1/song_requests/queue", nil)
	if err != nil {
		return RawQueue{}, err
	}
	req.Header.Set("Nightbot-Channel", channelID)
	resp, err := httpClient.Do(req)
	if err != nil {
		return RawQueue{}, err
	}
	defer resp.Body.Close()
	if err := checkQueueResponse(resp); err != nil {
		return RawQueue{}, err
	}
	var q RawQueue
	if err := json.NewDecoder(resp.Body).Decode(&q); err != nil {
		return RawQueue{}, err
	}
	return q, nil
}

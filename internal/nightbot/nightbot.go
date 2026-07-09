package nightbot

import (
	"fmt"
	"regexp"
	"strings"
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

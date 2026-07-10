package scrape

import (
	"time"

	"github.com/elricco/nightbot-scrape-go/internal/nightbot"
)

// CollectNewSongs extrahiert die Songs der Queue und gibt nur bisher unbekannte
// zurück. Neue TrackIDs werden in known aufgenommen (Mutation gewollt).
func CollectNewSongs(q nightbot.RawQueue, known map[string]bool, now time.Time) []nightbot.Song {
	songs := nightbot.ExtractSongs(q, now)
	fresh := make([]nightbot.Song, 0, len(songs))
	for _, s := range songs {
		if !known[s.TrackID] {
			known[s.TrackID] = true
			fresh = append(fresh, s)
		}
	}
	return fresh
}

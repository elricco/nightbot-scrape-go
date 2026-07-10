package scrape

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/elricco/nightbot-scrape-go/internal/csv"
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

// sleep wartet d oder bis ctx abgebrochen wird; false = abgebrochen.
func sleep(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

// RunOnce ruft die Queue einmal ab und hängt neue Songs an die CSV an.
func RunOnce(channelID, csvPath string) error {
	known, err := csv.ReadKnownTrackIDs(csvPath)
	if err != nil {
		return err
	}
	q, err := nightbot.FetchQueue(channelID)
	if err != nil {
		return err
	}
	for _, s := range CollectNewSongs(q, known, time.Now()) {
		if err := csv.AppendSong(csvPath, s); err != nil {
			return err
		}
		fmt.Printf("+ %s — %s (%s)\n", s.Title, s.Requester, s.URL)
	}
	return nil
}

// RunLoop pollt die Queue im Intervall bis ctx abgebrochen wird. Bei 429 wird
// exponentiell gebackofft (30s→300s), nach erfolgreichem Poll zurückgesetzt.
func RunLoop(ctx context.Context, channelID, csvPath string, interval time.Duration) error {
	known, err := csv.ReadKnownTrackIDs(csvPath)
	if err != nil {
		return err
	}
	fmt.Printf("Loaded %d known track(s) from %s.\n", len(known), csvPath)
	fmt.Printf("Polling every %s. Press Ctrl-C to stop.\n", interval)

	const baseBackoff = 30 * time.Second
	const maxBackoff = 300 * time.Second
	backoff := baseBackoff

	for {
		q, err := nightbot.FetchQueue(channelID)
		if err != nil {
			var rle *nightbot.RateLimitError
			if errors.As(err, &rle) {
				fmt.Fprintf(os.Stderr, "Rate limited (429). Backing off %s.\n", backoff)
				if !sleep(ctx, backoff) {
					return nil
				}
				backoff = min(backoff*2, maxBackoff)
				continue
			}
			fmt.Fprintf(os.Stderr, "Poll error: %s\n", err)
		} else {
			for _, s := range CollectNewSongs(q, known, time.Now()) {
				if err := csv.AppendSong(csvPath, s); err != nil {
					fmt.Fprintf(os.Stderr, "CSV write error: %s\n", err)
					continue
				}
				fmt.Printf("+ %s — %s (%s)\n", s.Title, s.Requester, s.URL)
			}
			backoff = baseBackoff
		}
		if !sleep(ctx, interval) {
			return nil
		}
	}
}

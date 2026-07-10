package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/elricco/nightbot-scrape-go/internal/nightbot"
	"github.com/elricco/nightbot-scrape-go/internal/scrape"
)

func main() {
	interval := flag.Int("interval", 10, "poll interval in seconds")
	out := flag.String("out", "", "CSV output path (default: song-requests-<username>.csv)")
	once := flag.Bool("once", false, "fetch once and exit")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: nightbot-scrape [flags] <public-queue-url>")
		fmt.Fprintln(os.Stderr, "  example: nightbot-scrape https://nightbot.tv/t/<username>/song_requests")
		flag.PrintDefaults()
	}
	flag.Parse()

	args := flag.Args()
	if len(args) < 1 {
		flag.Usage()
		os.Exit(1)
	}
	if *interval <= 0 {
		fmt.Fprintf(os.Stderr, "invalid --interval: must be a positive number, got %d\n", *interval)
		os.Exit(1)
	}

	provider, username, err := nightbot.ParsePublicURL(args[0])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	csvPath := *out
	if csvPath == "" {
		csvPath = fmt.Sprintf("song-requests-%s.csv", username)
	}

	channelID, err := nightbot.ResolveChannelID(provider, username)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("Resolved %s/%s to channel %s.\n", provider, username, channelID)

	if *once {
		if err := scrape.RunOnce(channelID, csvPath); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := scrape.RunLoop(ctx, channelID, csvPath, time.Duration(*interval)*time.Second); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

# nightbot-scrape

A single static Go binary that polls a public Nightbot song-request queue and appends every new song to a UTF-8 CSV (with BOM). No Node, no OAuth, no account — just a public queue URL. Scrape-only sibling of nightbot-queue-save.

## Usage

`nightbot-scrape [flags] <public-queue-url>`

Example: `nightbot-scrape https://nightbot.tv/t/<username>/song_requests`

### Flags

- `--interval <seconds>` — poll interval, default 10.
- `--out <path>` — CSV path, default `song-requests-<username>.csv`.
- `--once` — fetch once and exit (for cron / systemd timers).
- `--help` — show usage.

By default it polls forever and appends new songs; press Ctrl-C to stop. Rate limits (HTTP 429) trigger exponential backoff from 30s up to 300s.

## Install (prebuilt binary)

Download the binary for your platform from the [latest release](https://github.com/elricco/nightbot-scrape-go/releases/latest), make it executable, and run it. There is nothing else to install — the binary is statically linked and self-contained.

```
chmod +x nightbot-scrape-linux-amd64
./nightbot-scrape-linux-amd64 https://nightbot.tv/t/<username>/song_requests
```

Available builds: `nightbot-scrape-linux-amd64`, `nightbot-scrape-linux-arm64`, `nightbot-scrape-darwin-arm64`. On macOS, a binary downloaded from a browser may be quarantined; clear it with `xattr -d com.apple.quarantine ./nightbot-scrape-darwin-arm64`.

## Build from source

Requires Go 1.22+. `go build -o nightbot-scrape .`

Cross-compile Linux binaries: `./scripts/build.sh` writes `dist/nightbot-scrape-linux-amd64` and `-linux-arm64` (static, CGO disabled).

## CSV format

UTF-8 with BOM. Columns: `track_id,title,url,requester,duration_seconds,provider,first_seen_at`. Rows are deduplicated by `track_id`, so re-running against the same file only appends genuinely new songs. The format is byte-compatible with nightbot-queue-save, so the two tools can share a CSV.

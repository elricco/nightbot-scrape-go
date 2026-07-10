# Changelog

All notable changes to this project are documented here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.1.0] — 2026-07-10

First release. A single static Go binary that polls a public Nightbot song-request queue and appends every new song to a UTF-8 CSV (with BOM) — no Node, no OAuth, no account.

### Added

- Scrape a public queue by URL: resolve the channel via `GET /1/channels/{provider}/{username}`, then poll `GET /1/song_requests/queue` with the `Nightbot-Channel` header (no auth).
- Continuous poll loop (default) with exponential backoff on HTTP 429 (30s up to 300s) and a clean Ctrl-C stop.
- `--once` flag for a single fetch (cron / systemd timers).
- `--interval` and `--out` flags; CSV defaults to `song-requests-<username>.csv`.
- RFC-4180 CSV with UTF-8 BOM, deduplicated by `track_id` — byte-compatible with nightbot-queue-save.
- Cross-compiled static binaries for linux/amd64, linux/arm64, and darwin/arm64.

[0.1.0]: https://github.com/elricco/nightbot-scrape-go/releases/tag/v0.1.0

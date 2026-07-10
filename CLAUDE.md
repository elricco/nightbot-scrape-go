# CLAUDE.md

Kontext und Konventionen für dieses Repo.

## Zweck

Node-freie, scrape-only Schwester von `nightbot-queue-save`: ein einzelnes statisches Go-Binary, das eine öffentlich einsehbare Nightbot-Song-Request-Queue über ihre URL pollt und neue Songs dedupliziert in eine BOM-CSV schreibt. Kein OAuth, kein YouTube, keine `.env`. Design-Spec unter `docs/superpowers/specs/2026-07-10-go-scrape-design.md`.

## Befehle

- `go build -o nightbot-scrape .` — Binary bauen.
- `go test ./...` — Unit-Tests.
- `go vet ./...` — statische Prüfung.
- `./scripts/build.sh` — Cross-Compile nach `dist/` (linux/amd64, linux/arm64, darwin/arm64).

## Architektur

- `main.go` — Flag-Parsing, Dispatch, Wiring.
- `internal/nightbot/` — `ParsePublicURL`, `ResolveChannelID`, `FetchQueue`, `ExtractSongs`, Typen, `RateLimitError`.
- `internal/csv/` — RFC-4180-CSV (BOM), Dedup über `track_id` (Spalte 0).
- `internal/scrape/` — `CollectNewSongs` (rein, testbar), `RunOnce`, `RunLoop` (Poll + Backoff + ctx-Cancel).

## Konventionen

- Nur Go-Standardbibliothek, keine externen Dependencies.
- TDD: reine Logik (URL-Parsing, CSV, Extraktion, Dedup) und HTTP (via httptest) sind unit-getestet. Der reale Poll-Loop wird manuell E2E verifiziert.
- API-Base-URL hartkodiert; in Tests über `nightbot.BaseURL` überschreibbar.
- Niemals CSVs oder `dist/` committen (siehe `.gitignore`).
- README/Release-Notes auf Englisch (public-facing).

## Nightbot-API

- Channel-Auflösung: `GET /1/channels/{provider}/{username}`.
- Queue: `GET /1/song_requests/queue` mit Header `Nightbot-Channel: <channelID>` (kein Auth).

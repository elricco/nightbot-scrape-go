# Go Scrape-Only Version — Design Spec

Datum: 2026-07-10

## Zweck

Eine neue, eigenständige Node-freie Variante des Tools: ein einzelnes statisches Go-Binary, das eine öffentlich einsehbare Nightbot-Song-Request-Queue über ihre URL pollt und jeden neuen Song dedupliziert in eine UTF-8-CSV (mit BOM) schreibt.

Die Version deckt **ausschließlich** den Scrape-Anwendungsfall ab. Sie enthält bewusst **nicht**:

- Nightbot-OAuth-Login / API-Mode (`login`, `watch`)
- Token-Handling / `tokens.json`
- YouTube-Playlist-Sync und YouTube-OAuth
- `.env`-Konfiguration

Ziel ist „läuft auf Linux ohne Probleme, ohne Node": ein Artefakt hinkopieren und ausführen, keine Runtime- oder Paketinstallation nötig.

## Abgrenzung zum bestehenden Projekt

Das bestehende TypeScript-Projekt (`nightbot-queue-save`) bleibt unverändert. Die Go-Version entsteht in einem **komplett separaten Git-Repository** namens `nightbot-scrape-go` mit eigenen Releases, Tags und README. Es gibt keine geteilte Toolchain und keinen gemeinsamen Branch.

Diese Spec lebt im TS-Repo, weil das Go-Repo zum Zeitpunkt des Entwurfs noch nicht existiert; sie beschreibt vollständig, was im neuen Repo gebaut wird.

## Laufmodell

- **Default:** Dauerschleife — pollt endlos im Intervall, hängt neue Songs an die CSV an, sauberer Stopp bei Ctrl-C. Entspricht dem Verhalten des jetzigen `scrape`.
- **`--once`:** genau ein Abruf, CSV schreiben, beenden (für cron / systemd-timer). Kein Backoff-Loop.

## Konfiguration

Ausschließlich über CLI-Flags mit sinnvollen Defaults — keine `.env`, keine Env-Vars.

```
nightbot-scrape [flags] <public-queue-url>

Flags:
  --interval <sekunden>   Poll-Intervall (Default 10)
  --out <pfad>            CSV-Pfad (Default: song-requests-<username>.csv)
  --once                  Genau ein Abruf, dann beenden
  --help
```

Der `<username>` für den Default-Dateinamen wird aus der geparsten URL abgeleitet (wie heute in `buildPublicConfig`). Ein ungültiges `--interval` (≤ 0 oder nicht-numerisch) ist ein fataler Startfehler mit klarer Meldung.

## Repo-Struktur

```
nightbot-scrape-go/
  main.go              # Flag-Parsing, CLI-Dispatch, Wiring
  internal/
    nightbot/
      nightbot.go      # ParsePublicURL, ResolveChannelID, FetchQueue, ExtractSongs
      nightbot_test.go
    csv/
      csv.go           # BOM-Header, RFC-4180-Escape, AppendSong, ReadKnownTrackIDs
      csv_test.go
    scrape/
      scrape.go        # RunLoop (Poll + Backoff + SIGINT), RunOnce, CollectNewSongs
      scrape_test.go
  scripts/
    build.sh           # Cross-Compile nach dist/
  go.mod               # module …, go 1.22, KEINE externen Dependencies
  README.md            # Englisch (public-facing)
  LICENSE
  .gitignore           # *.csv, /dist
```

Nur Go-Standardbibliothek: `net/http`, `encoding/json`, `flag`, `os/signal`, `context`, `time`. Keine externen HTTP-, CSV- oder Framework-Abhängigkeiten.

## Modul-Design

Direkte Abbildung der bestehenden TS-Scrape-Logik nach Go:

| TS heute | Go |
|---|---|
| `parsePublicUrl` | `nightbot.ParsePublicURL(input string) (provider, username string, err error)` |
| `resolveChannelId` | `nightbot.ResolveChannelID(provider, username string) (string, error)` |
| `fetchPublicQueue` | `nightbot.FetchQueue(channelID string) (RawQueue, error)` |
| `extractSongs` / `mapItem` | `nightbot.ExtractSongs(q RawQueue, now time.Time) []Song` |
| `checkQueueResponse` (429 → `status`) | Fehler-Typ `nightbot.RateLimitError` |
| `csv.ts` | `csv.AppendSong`, `csv.ReadKnownTrackIDs`, `csv.escapeField` |
| `collectNewSongs` | `scrape.CollectNewSongs(q RawQueue, known map[string]bool, now time.Time) []Song` |
| `runWatchLoop` / `scrape` | `scrape.RunLoop` / `scrape.RunOnce` |

Die API-Base-URL bleibt hartkodiert auf `https://api.nightbot.tv` (im `nightbot`-Paket). Der öffentliche Queue-Abruf nutzt unverändert den Header `Nightbot-Channel: <channelID>`. Die Channel-Auflösung geht über `GET /1/channels/{provider}/{username}`.

`RawQueue`/`Song` entsprechen den TS-Typen: `RawQueue` mit `_currentSong` und `queue[]`; jedes Item hat `track` (`providerId`, `provider`, `title`, `url`, `duration`) und `user` (`displayName`, `name`). `ExtractSongs` überspringt Items ohne `track.providerId`, mappt `_currentSong` gefolgt von `queue`, und setzt `firstSeenAt` auf `now`.

## CSV-Kompatibilität

Byte-kompatibel zur TS-Version, damit CSVs zwischen beiden Tools austauschbar sind:

- UTF-8-**BOM** (`﻿`) am Dateianfang.
- Identischer 7-Spalten-Header: `track_id,title,url,requester,duration_seconds,provider,first_seen_at`.
- RFC-4180-Escaping: ein Feld wird nur gequotet, wenn es `"`, `,`, `\n` oder `\r` enthält; enthaltene `"` werden verdoppelt.
- Zeilenende `\n`.
- Dedup über `track_id` (Spalte 0): beim Start werden bekannte Track-IDs aus der CSV gelesen; nur unbekannte werden angehängt.
- Der Header wird nur geschrieben, wenn die Datei fehlt oder leer ist (append-freundlich).

## Fehler- & Loop-Verhalten

- **429 (Rate Limit):** exponentieller Backoff 30 s → max. 300 s; nach einem erfolgreichen Poll auf 30 s zurückgesetzt. (Wie im TS-`runWatchLoop`.)
- **Sonstige Poll-Fehler:** werden auf stderr geloggt, die Schleife läuft weiter.
- **SIGINT (Ctrl-C):** sauberer Stopp über `context.Context`; laufender Sleep wird abgebrochen.
- **Channel-not-found (404) bei `ResolveChannelID`:** fataler Startfehler mit klarer Meldung, Exit-Code 1. Die Auflösung passiert einmal vor dem Loop.
- **`--once`:** kein Backoff-Loop — ein Abruf, CSV schreiben; Exit-Code je nach Erfolg (0 bei Erfolg, 1 bei Fehler).

## Tests

Go-`testing` für die reine Logik, spiegelt die TS-TDD-Abdeckung:

- `ParsePublicURL`: gültige URLs (mit/ohne Schema, Pfad-Varianten), ungültige/leere Eingaben.
- `escapeField` und ein CSV-Roundtrip (schreiben → parsen → gleiche Felder).
- `ExtractSongs`: aus `_currentSong` + `queue`, Items ohne `providerId` übersprungen, fehlende optionale Felder.
- `CollectNewSongs`: Dedup gegen die `known`-Menge.
- HTTP-abhängige Funktionen (`ResolveChannelID`, `FetchQueue`) über `httptest.Server`, inkl. 404- und 429-Pfad.

Der reale Netzwerk-Poll-Loop wird manuell E2E verifiziert (wie im TS-Projekt).

## Distribution

- `go build` erzeugt lokal ein Binary.
- `scripts/build.sh` cross-kompiliert nach `dist/` für `linux/amd64` und `linux/arm64` (optional `darwin/arm64` zum lokalen Testen). Statisch, CGO deaktiviert.
- Releases über GitHub Releases mit angehängten Binaries; SemVer-Tags im Format `vX.Y.Z`.
- README bewusst auf Englisch (public-facing).

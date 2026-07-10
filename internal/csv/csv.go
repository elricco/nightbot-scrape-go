package csv

import (
	"os"
	"strconv"
	"strings"

	"github.com/elricco/nightbot-scrape-go/internal/nightbot"
)

const bom = "\uFEFF"

var header = []string{"track_id", "title", "url", "requester", "duration_seconds", "provider", "first_seen_at"}

func escapeField(v string) string {
	if strings.ContainsAny(v, "\",\n\r") {
		return `"` + strings.ReplaceAll(v, `"`, `""`) + `"`
	}
	return v
}

func formatRow(fields []string) string {
	escaped := make([]string, len(fields))
	for i, f := range fields {
		escaped[i] = escapeField(f)
	}
	return strings.Join(escaped, ",")
}

func songToFields(s nightbot.Song) []string {
	return []string{
		s.TrackID,
		s.Title,
		s.URL,
		s.Requester,
		strconv.Itoa(s.DurationSeconds),
		s.Provider,
		s.FirstSeenAt,
	}
}

// parseCSV portiert den RFC-4180-Parser der TS-Version; entfernt ein führendes BOM.
func parseCSV(text string) [][]string {
	text = strings.TrimPrefix(text, bom)
	rows := [][]string{}
	field := strings.Builder{}
	row := []string{}
	inQuotes := false
	runes := []rune(text)
	for i := 0; i < len(runes); i++ {
		c := runes[i]
		if inQuotes {
			if c == '"' {
				if i+1 < len(runes) && runes[i+1] == '"' {
					field.WriteRune('"')
					i++
					continue
				}
				inQuotes = false
				continue
			}
			field.WriteRune(c)
			continue
		}
		switch c {
		case '"':
			inQuotes = true
		case ',':
			row = append(row, field.String())
			field.Reset()
		case '\n':
			row = append(row, field.String())
			rows = append(rows, row)
			row = []string{}
			field.Reset()
		case '\r':
			// skip
		default:
			field.WriteRune(c)
		}
	}
	if field.Len() > 0 || len(row) > 0 {
		row = append(row, field.String())
		rows = append(rows, row)
	}
	return rows
}

// AppendSong hängt einen Song an die CSV an und schreibt Header + BOM, falls die
// Datei fehlt oder leer ist.
func AppendSong(path string, s nightbot.Song) error {
	needsHeader := false
	if info, err := os.Stat(path); os.IsNotExist(err) {
		needsHeader = true
	} else if err == nil && info.Size() == 0 {
		needsHeader = true
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	if needsHeader {
		if _, err := f.WriteString(bom + formatRow(header) + "\n"); err != nil {
			return err
		}
	}
	_, err = f.WriteString(formatRow(songToFields(s)) + "\n")
	return err
}

// ReadKnownTrackIDs liest die bereits gespeicherten track_id-Werte (Spalte 0).
func ReadKnownTrackIDs(path string) (map[string]bool, error) {
	ids := map[string]bool{}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return ids, nil
	}
	if err != nil {
		return nil, err
	}
	rows := parseCSV(string(data))
	for r := 1; r < len(rows); r++ { // Header überspringen
		if len(rows[r]) > 0 && rows[r][0] != "" {
			ids[rows[r][0]] = true
		}
	}
	return ids, nil
}

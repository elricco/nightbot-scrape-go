package nightbot

type RawTrack struct {
	ProviderID string `json:"providerId"`
	Provider   string `json:"provider"`
	Title      string `json:"title"`
	URL        string `json:"url"`
	Duration   int    `json:"duration"`
}

type RawUser struct {
	DisplayName string `json:"displayName"`
	Name        string `json:"name"`
}

type RawItem struct {
	Track *RawTrack `json:"track"`
	User  *RawUser  `json:"user"`
}

type RawQueue struct {
	CurrentSong *RawItem  `json:"_currentSong"`
	Queue       []RawItem `json:"queue"`
}

type Song struct {
	TrackID         string
	Title           string
	URL             string
	Requester       string
	DurationSeconds int
	Provider        string
	FirstSeenAt     string // RFC3339 (UTC)
}

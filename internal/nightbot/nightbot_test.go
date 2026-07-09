package nightbot

import "testing"

func TestParsePublicURL(t *testing.T) {
	cases := []struct {
		in       string
		provider string
		username string
	}{
		{"https://nightbot.tv/t/foo/song_requests", "t", "foo"},
		{"http://nightbot.tv/t/foo/song_requests", "t", "foo"},
		{"t/foo/song_requests", "t", "foo"},
		{"  https://nightbot.tv/t/foo/song_requests  ", "t", "foo"},
	}
	for _, c := range cases {
		p, u, err := ParsePublicURL(c.in)
		if err != nil {
			t.Fatalf("ParsePublicURL(%q) unexpected error: %v", c.in, err)
		}
		if p != c.provider || u != c.username {
			t.Errorf("ParsePublicURL(%q) = %q,%q; want %q,%q", c.in, p, u, c.provider, c.username)
		}
	}
}

func TestParsePublicURLInvalid(t *testing.T) {
	for _, in := range []string{"", "   ", "https://nightbot.tv/t", "t"} {
		if _, _, err := ParsePublicURL(in); err == nil {
			t.Errorf("ParsePublicURL(%q) expected error, got nil", in)
		}
	}
}

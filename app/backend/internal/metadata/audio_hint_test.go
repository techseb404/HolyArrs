package metadata

import (
	"slices"
	"testing"
)

func TestAudioHint(t *testing.T) {
	fr := func(typ, name string) []DetailVideo {
		return []DetailVideo{{Key: "k", Type: typ, Name: name, Language: "fr"}}
	}
	for _, c := range []struct {
		name, lang, original string
		released             []string
		videos               []DetailVideo
		want                 string
	}{
		{"dubbed trailer", "fr-ca", "en", nil, fr("Trailer", "Bande-annonce VF"), "likely"},
		{"subtitled trailer", "fr", "en", nil, fr("Trailer", "Bande-annonce VOSTFR"), "possible"},
		{"teaser", "fr", "en", nil, fr("Teaser", "Aperçu"), "possible"},
		{"released in France", "fr-ca", "en", []string{"FR"}, nil, "possible"},
		{"released in France only", "es", "en", []string{"FR"}, fr("Trailer", "VF"), "none"},
		{"Latin America is not Spain", "es-419", "en", []string{"ES"}, nil, "none"},
		{"a country that subtitles", "nl", "en", []string{"NL"}, nil, "none"},
		{"made in it", "fr-ca", "fr", nil, nil, "original"},
		{"Norwegian", "nb", "no", nil, nil, "original"},
	} {
		h := AudioHintFor(Details{DiscoverItem: DiscoverItem{TMDBID: "1"}, OriginalLanguage: c.original, ReleasedIn: c.released}, c.videos, c.lang)
		if h == nil || h.Level != c.want || h.Language != c.lang {
			t.Errorf("%s: %+v, want %s", c.name, h, c.want)
		}
	}
	if h := AudioHintFor(Details{DiscoverItem: DiscoverItem{TMDBID: "1"}}, nil, "en"); h != nil {
		t.Errorf("an English page has a hint: %+v", h)
	}
}

func TestDubReleases(t *testing.T) {
	var in []tmdbReleaseCountry
	for _, c := range []string{"US", "FR", "NL", "MX"} {
		x := tmdbReleaseCountry{Country: c}
		x.Dates = append(x.Dates, struct {
			Date string `json:"release_date"`
			Type int    `json:"type"`
		}{"2024-01-01", 3})
		in = append(in, x)
	}
	if got := dubReleases(append(in, tmdbReleaseCountry{Country: "DE"})); !slices.Equal(got, []string{"MX", "FR"}) {
		t.Errorf("%v", got)
	}
}

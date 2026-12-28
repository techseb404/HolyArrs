package metadata

import (
	"regexp"
	"slices"
	"strings"
)

// AudioHint says how likely a movie has audio in the reader's language. No
// metadata source lists dubs, so it is read from signs: the original
// language, a trailer in that language, a release where movies are dubbed.
type AudioHint struct {
	Language string `json:"language"` // the app language it is about
	// Level is original (made in it), likely (a trailer speaks it), possible
	// (released where movies are usually dubbed in it, or only a teaser or a
	// subtitled trailer) or none (no sign, which does not mean no dub).
	Level string `json:"level"`
}

// dubCountry is, per language, the country where a foreign movie in theaters
// is usually dubbed into it. Countries that mostly subtitle are left out: a
// release there says nothing.
var dubCountry = map[string]string{"fr": "FR", "de": "DE", "it": "IT", "es": "ES", "hu": "HU", "cs": "CZ", "sk": "SK", "tr": "TR", "ru": "RU", "uk": "UA", "ja": "JP", "th": "TH"}

// dubCountryOf is dubCountry for an app language: the dub of a region with
// its own (Latin America, Brazil), else the language's.
func dubCountryOf(lang string) string {
	switch lang {
	case "es-419":
		return "MX"
	case "pt-br":
		return "BR"
	case "pt-pt":
		return ""
	}
	base, _, _ := strings.Cut(lang, "-")
	return dubCountry[base]
}

// subtitledTrailer matches a trailer name saying its audio is the original.
var subtitledTrailer = regexp.MustCompile(`(?i)\b(vost\w*|vo|omu|ov|sub(s|bed|titled)?)\b|sous-titr|subtitul|untertitel|sottotitol|legendad`)

// AudioHintFor is the hint for a page in lang, with videos as that page
// lists them; nil on an English page.
func AudioHintFor(d Details, videos []DetailVideo, lang string) *AudioHint {
	code := TMDBCode(lang)
	if code == "en" || d.TMDBID == "" {
		return nil
	}
	h := &AudioHint{Language: lang, Level: "none"}
	if d.OriginalLanguage == code || (code == "zh" && d.OriginalLanguage == "cn") {
		h.Level = "original"
		return h
	}
	if c := dubCountryOf(lang); c != "" && slices.Contains(d.ReleasedIn, c) {
		h.Level = "possible"
	}
	app, _, _ := strings.Cut(lang, "-")
	for _, v := range videos {
		if v.Language != app {
			continue
		}
		if v.Type == "Trailer" && !subtitledTrailer.MatchString(v.Name) {
			h.Level = "likely"
			return h
		}
		h.Level = "possible"
	}
	return h
}

// dubReleases are the countries of dubCountryOf among a movie's releases.
func dubReleases(results []tmdbReleaseCountry) []string {
	var out []string
	for _, lang := range textLanguages {
		c := dubCountryOf(lang)
		if c != "" && !slices.Contains(out, c) && slices.ContainsFunc(results, func(r tmdbReleaseCountry) bool { return r.Country == c && len(r.Dates) > 0 }) {
			out = append(out, c)
		}
	}
	return out
}

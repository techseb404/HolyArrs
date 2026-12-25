package metadata

import (
	"strconv"
	"strings"
	"unicode"
)

// episodeWords are the words TMDB puts beside a number ("Épisode 3") as the
// name of an episode it has no translation for, one word per language.
var episodeWords = func() map[string]bool {
	out := map[string]bool{}
	for _, w := range []string{"Episode", "Épisode", "Episodio", "Episódio", "Episodi", "Episodul", "Epizoda", "Epizóda", "Epizod", "Epizode",
		"Folge", "Aflevering", "Avsnitt", "Afsnit", "Jakso", "Odcinek", "Bölüm", "rész", "Tập", "Επεισόδιο",
		"Эпизод", "Епизод", "Епізод", "Серия", "Серія", "Епизода", "פרק", "الحلقة", "第集", "第話", "第话", "에피소드", "화", "ตอนที่"} {
		letters, _ := splitName(w)
		out[letters] = true
	}
	return out
}()

// splitName is a name's letters in lower case and its digits, each run
// together.
func splitName(name string) (letters, digits string) {
	var l, d strings.Builder
	for _, r := range name {
		switch {
		case unicode.IsDigit(r):
			d.WriteRune(r)
		case unicode.IsLetter(r):
			l.WriteRune(unicode.ToLower(r))
		}
	}
	return l.String(), d.String()
}

// numberedEpisode says whether name only counts the episode ("Épisode 3",
// "第3集") instead of naming it.
func numberedEpisode(name string, number int) bool {
	letters, digits := splitName(name)
	n, err := strconv.Atoi(digits)
	return err == nil && n == number && episodeWords[letters]
}

// EpisodeName is the name to show for an episode: its translated name,
// unless that is empty or only counts the episode while the name it has
// says more.
func EpisodeName(name, translated string, number int) string {
	translated = strings.TrimSpace(translated)
	if translated == "" {
		return name
	}
	real := strings.TrimSpace(name)
	if real != "" && !strings.EqualFold(real, "TBA") && !numberedEpisode(real, number) && numberedEpisode(translated, number) {
		return name
	}
	return translated
}

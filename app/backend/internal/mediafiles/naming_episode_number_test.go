package mediafiles

import "testing"

// A translated name that only counts the episode never replaces a real one.
func TestNamingLanguageKeepsRealEpisodeName(t *testing.T) {
	old := EpisodeNamer
	t.Cleanup(func() { EpisodeNamer = old })
	EpisodeNamer = func(string, int, string) map[int]string {
		return map[int]string{1: "Épisode 1", 2: "Le Choixpeau"}
	}
	s := NamingDefaults()
	s.TitleLanguage, s.EpisodePattern = "fr-ca", "{title} - {episode} - {episode_title}"
	f := EpisodeFacts{NameFacts: NameFacts{Title: "Harry Potter", TMDB: "1", Ext: ".mkv"}, Order: OrderAired, Season: 1, Episodes: []int{1, 2}, Titles: []string{"The Boy Who Lived", "The Sorting Hat"}}
	if got, want := EpisodeFile(s, f), "Harry Potter - S01E01-E02 - The Boy Who Lived + Le Choixpeau.mkv"; got != want {
		t.Fatalf("%q, want %q", got, want)
	}
}

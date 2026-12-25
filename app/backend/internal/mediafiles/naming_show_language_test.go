package mediafiles

import "testing"

// Shows follow the movie name language until they get their own.
func TestShowNameLanguage(t *testing.T) {
	oldTitle, oldEpisode := TitleNamer, EpisodeNamer
	t.Cleanup(func() { TitleNamer, EpisodeNamer = oldTitle, oldEpisode })
	TitleNamer = func(kind, _, lang string) string { return kind + " " + lang }
	EpisodeNamer = func(_ string, _ int, lang string) map[int]string { return map[int]string{1: "Name " + lang} }
	facts := NameFacts{Title: "Stored", Year: 2020, TMDB: "1", Ext: ".mkv"}
	ep := EpisodeFacts{NameFacts: facts, Order: OrderAired, Season: 1, Episodes: []int{1}, Titles: []string{"Pilot"}}
	for _, c := range []struct{ movies, shows, movie, folder, file string }{
		{"", "", "Stored (2020)", "S/Stored (2020)", "Stored - S01E01 - Pilot.mkv"},
		{"fr-ca", "", "movie fr-ca (2020)", "S/show fr-ca (2020)", "show fr-ca - S01E01 - Name fr-ca.mkv"},
		{"fr-ca", "en", "movie fr-ca (2020)", "S/Stored (2020)", "Stored - S01E01 - Pilot.mkv"},
		{"fr-ca", "de", "movie fr-ca (2020)", "S/show de (2020)", "show de - S01E01 - Name de.mkv"},
		{"", "fr", "Stored (2020)", "S/show fr (2020)", "show fr - S01E01 - Name fr.mkv"},
	} {
		s := NamingDefaults()
		s.TitleLanguage, s.ShowTitleLanguage, s.ShowGroupByLetter = c.movies, c.shows, true
		s.EpisodePattern = "{title} - {episode} - {episode_title}"
		if err := s.Validate(); err != nil {
			t.Fatal(err)
		}
		if got := Folder(s, facts); got != c.movie {
			t.Errorf("%+v: movie folder %q", c, got)
		}
		if got := ShowFolderIn(s, facts); got != c.folder {
			t.Errorf("%+v: show folder %q", c, got)
		}
		if got := EpisodeFile(s, ep); got != c.file {
			t.Errorf("%+v: episode file %q", c, got)
		}
	}
	s := NamingDefaults()
	s.ShowTitleLanguage = "xx"
	if s.Validate() == nil {
		t.Fatal("odd show language accepted")
	}
}

// Letter folders take the show language's name, not the movie one's.
func TestShowLetterFolderLanguage(t *testing.T) {
	old := TitleNamer
	t.Cleanup(func() { TitleNamer = old })
	TitleNamer = func(_, _, lang string) string { return map[string]string{"fr": "Zorro", "de": "Adler"}[lang] }
	s := NamingDefaults()
	s.TitleLanguage, s.ShowTitleLanguage, s.ShowGroupByLetter = "fr", "de", true
	if got := ShowFolderIn(s, NameFacts{Title: "Stored", Year: 2020, TMDB: "1"}); got != "A/Adler (2020)" {
		t.Fatalf("show folder %q", got)
	}
}

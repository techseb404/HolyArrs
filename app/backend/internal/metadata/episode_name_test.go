package metadata

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEpisodeName(t *testing.T) {
	for _, c := range []struct {
		name, translated string
		number           int
		want             string
	}{
		{"The Boy Who Lived", "Le Survivant", 1, "Le Survivant"},
		{"The Boy Who Lived", "Épisode 1", 1, "The Boy Who Lived"},
		{"The Boy Who Lived", "épisode 01", 1, "The Boy Who Lived"},
		{"The Boy Who Lived", "第1集", 1, "The Boy Who Lived"},
		{"The Boy Who Lived", "1. rész", 1, "The Boy Who Lived"},
		{"The Boy Who Lived", " ", 1, "The Boy Who Lived"},
		{"Episode 1", "Épisode 1", 1, "Épisode 1"},
		{"TBA", "Épisode 1", 1, "Épisode 1"},
		{"", "Épisode 1", 1, "Épisode 1"},
		{"The Return", "Épisode 7", 3, "Épisode 7"},
		{"Chapter One", "Chapitre 1", 1, "Chapitre 1"},
		{"11", "11", 1, "11"},
	} {
		if got := EpisodeName(c.name, c.translated, c.number); got != c.want {
			t.Errorf("EpisodeName(%q, %q, %d) = %q, want %q", c.name, c.translated, c.number, got, c.want)
		}
	}
}

// A region with no season text of its own reads the wider language, and what
// the region does have wins.
func TestSeasonTextRegionFallsBack(t *testing.T) {
	down := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch lang := r.URL.Query().Get("language"); {
		case r.URL.Path == "/3/tv/8/season/1" && lang == "fr-CA":
			_, _ = w.Write([]byte(`{"episodes":[{"episode_number":1,"name":"Bonne fête"},{"episode_number":2,"name":"Épisode 2"},{"episode_number":3,"name":"Épisode 3"}]}`))
		case r.URL.Path == "/3/tv/8/season/1" && lang == "fr-FR" && !down:
			_, _ = w.Write([]byte(`{"episodes":[{"episode_number":1,"name":"Joyeux anniversaire","overview":"Un"},{"episode_number":2,"name":"Le Choixpeau"},{"episode_number":3,"name":"Épisode 3"}]}`))
		default:
			w.WriteHeader(404)
		}
	}))
	t.Cleanup(srv.Close)
	check := func(want map[int]TitleText) {
		t.Helper()
		got, err := newTMDB(srv, fakeCred).SeasonText(context.Background(), "8", 1, "fr-ca")
		if err != nil || len(got) != len(want) {
			t.Fatalf("%+v %v", got, err)
		}
		for n, x := range want {
			if got[n] != x {
				t.Errorf("episode %d: %+v, want %+v", n, got[n], x)
			}
		}
	}
	check(map[int]TitleText{1: {Name: "Bonne fête", Overview: "Un"}, 2: {Name: "Le Choixpeau"}, 3: {Name: "Épisode 3"}})
	down = true
	check(map[int]TitleText{1: {Name: "Bonne fête"}, 2: {Name: "Épisode 2"}, 3: {Name: "Épisode 3"}})
}

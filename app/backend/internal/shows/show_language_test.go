package shows

import (
	"context"
	"testing"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
)

// A show whose source names no original language gets TMDB's, and a refresh
// that finds none anywhere keeps the one it had.
func TestShowLanguageFromTMDB(t *testing.T) {
	svc, s, _, maze := addShowService(t)
	ctx := context.Background()
	addShowFolder(t, s)
	sh := labShow("tvmaze", "300")
	sh.IDs["tmdb"] = "100"
	maze.set(sh, "tvmaze:300", "tvdb:200", "imdb:tt0100")
	said := ""
	svc.ShowLanguage = func(_ context.Context, id string) string {
		if id != "100" {
			t.Errorf("asked for %q", id)
		}
		return said
	}
	id, _, err := svc.AddShow(ctx, "tvmaze:300", ShowAddOptions{Source: "tvmaze"}, domain.System)
	if err != nil {
		t.Fatal(err)
	}
	refreshed := func() string {
		t.Helper()
		if _, err := svc.RefreshShow(ctx, id, domain.System, nil); err != nil {
			t.Fatal(err)
		}
		var ti mediafiles.Title
		if err := database.Get(ctx, s.Read(), "titles", id, &ti); err != nil {
			t.Fatal(err)
		}
		return ti.Original()
	}
	if got := refreshed(); got != "" {
		t.Fatalf("known nowhere: %q", got)
	}
	said = "en"
	if got := refreshed(); got != "en" {
		t.Fatalf("TMDB knows it: %q", got)
	}
	said = ""
	if got := refreshed(); got != "en" {
		t.Fatalf("TMDB does not answer: %q, want the one it had", got)
	}
	// The source's own answer comes first.
	sh.OriginalLanguage, said = "fr", "en"
	maze.set(sh, "tvmaze:300", "tvdb:200", "imdb:tt0100")
	if got := refreshed(); got != "fr" {
		t.Fatalf("the source names it: %q", got)
	}
}

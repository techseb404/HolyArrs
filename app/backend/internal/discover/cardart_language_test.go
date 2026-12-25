package discover

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
	"github.com/HolyArrs/holyarrs/app/backend/internal/metadata"
	engine "github.com/HolyArrs/holyarrs/app/backend/internal/suggest"
)

type frenchLogos struct{ *metadata.Static }

func (frenchLogos) CardImages(_ context.Context, _, _, lang string) (metadata.CardImages, error) {
	code, path := "en", "en.png"
	if lang == "fr-ca" {
		code, path = "fr", "fr.png"
	}
	return metadata.CardImages{Logos: []metadata.CardImage{{Path: path, Lang: &code}}}, nil
}

// An English pick does not stop the page's own language from being asked for:
// it shows meanwhile, and the next answer has the right logo.
func TestCardArtAsksForPageLanguage(t *testing.T) {
	t.Parallel()
	s, err := database.Open(t.TempDir(), database.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	c := &CardArt{Store: func() *database.Store { return s }, Metadata: func() metadata.Provider { return frenchLogos{metadata.Lab()} }, Gap: time.Millisecond}
	wait := func() {
		t.Helper()
		for i := 0; i < 500; i++ {
			if !c.Running() {
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
		t.Fatal("card art filler did not finish")
	}
	c.QueueItems(context.Background(), []engine.Item{{Kind: "movie", TMDBID: "7"}, {Kind: "movie", TMDBID: "8"}})
	wait()
	r := httptest.NewRequest("GET", "/x", nil)
	r.Header.Set("X-HolyArrs-Language", "fr-ca")
	ts := []mediafiles.Title{{Kind: "movie", MetadataSource: "tmdb", SourceIDs: map[string]string{"tmdb": "7"}}}
	if got := c.Library(r, ts)["movie:7"].Logo; got != "en.png" {
		t.Fatalf("first Library answer %q", got)
	}
	wait()
	if got := c.Library(r, ts)["movie:7"].Logo; got != "fr.png" {
		t.Fatalf("next Library answer %q", got)
	}
	if got := c.Lookup(r, "movie", map[string]string{"8": ""})["8"].Logo; got != "en.png" {
		t.Fatalf("first search answer %q", got)
	}
	wait()
	if got := c.Lookup(r, "movie", map[string]string{"8": ""})["8"].Logo; got != "fr.png" {
		t.Fatalf("next search answer %q", got)
	}
	n := c.Fetched()
	c.Library(r, ts)
	wait()
	if c.Fetched() != n {
		t.Fatal("a kept pick was asked for again")
	}
}

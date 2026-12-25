package main

import (
	"encoding/json"
	"sync/atomic"
	"testing"
)

// Library titles found by a search are named in the asking person's language,
// as in the Library itself, without asking outside for it.
//
// route: GET /api/v1/library/search
// route: GET /api/v1/search
func TestSearchNamesLibraryTitlesInPersonsLanguage(t *testing.T) {
	t.Parallel()
	var hits atomic.Int32
	srv, _ := discoverRig(t, languageTMDB(t, &hits))
	es := map[string]string{"X-HolyArrs-Language": "es"}
	_ = titleText(t, srv.URL+"/api/v1/metadata/movie/11", es)
	nameOf := func(path string, header map[string]string) string {
		t.Helper()
		b, _ := askIn(t, srv.URL+path, header)
		var a struct {
			Titles []struct {
				Name string            `json:"name"`
				IDs  map[string]string `json:"ids"`
			} `json:"titles"`
		}
		if err := json.Unmarshal(b, &a); err != nil {
			t.Fatal(err)
		}
		for _, x := range a.Titles {
			if x.IDs["tmdb"] == "11" {
				return x.Name
			}
		}
		t.Fatalf("no movie 11 in %s: %s", path, b)
		return ""
	}
	before := hits.Load()
	for _, path := range []string{"/api/v1/library/search?q=M11", "/api/v1/search?q=M11"} {
		if got := nameOf(path, es); got != "Once" {
			t.Errorf("Spanish %s: %q", path, got)
		}
		if got := nameOf(path, nil); got != "M11" {
			t.Errorf("English %s: %q", path, got)
		}
	}
	if hits.Load() != before {
		t.Errorf("Library search asked outside: %d -> %d", before, hits.Load())
	}
}

package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/url"
	"slices"
	"testing"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
)

// A title is found whichever way its joined letters are typed.
//
// route: GET /api/v1/library/search
// route: GET /api/v1/titles
func TestTitleSearchJoinedLetters(t *testing.T) {
	t.Parallel()
	srv, s, _ := setup(t)
	err := s.Write(context.Background(), func(tx *sql.Tx) error {
		for _, title := range []mediafiles.Title{
			{Kind: "movie", Name: "Heart of the Beast", SortName: "heart of the beast", Aliases: []string{"Au Cœur de la Bête"}},
			{Kind: "movie", Name: "De battre mon coeur", SortName: "de battre mon coeur"},
			{Kind: "movie", Name: "Æon Flux", SortName: "æon flux"},
			{Kind: "movie", Name: "Joe", SortName: "joe"},
		} {
			title.MetadataSource, title.WhyAdded, title.State = "tmdb", "by_hand", "active"
			title.NewPartsPolicy, title.ReleaseGate, title.GateDriver, title.Status = "all", "released", "none", "released"
			if _, err := database.Insert(tx, "titles", &title, domain.System); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		q    string
		want []string
	}{
		{"coeur", []string{"De battre mon coeur", "Heart of the Beast"}},
		{"cœur", []string{"De battre mon coeur", "Heart of the Beast"}},
		{"CŒUR", []string{"De battre mon coeur", "Heart of the Beast"}},
		{"COEUR", []string{"De battre mon coeur", "Heart of the Beast"}},
		{"au coeur de la bete", []string{"Heart of the Beast"}},
		{"coe", []string{"De battre mon coeur", "Heart of the Beast"}},
		{"aeon", []string{"Æon Flux"}},
		{"joe", []string{"Joe"}},
		{"coeurs", []string{}},
	} {
		for _, path := range []string{"/api/v1/library/search?kind=movie&q=", "/api/v1/titles?q="} {
			var a struct {
				Titles []TitleView `json:"titles"`
			}
			if err := json.Unmarshal(do(t, "GET", srv.URL+path+url.QueryEscape(c.q), "", 200), &a); err != nil {
				t.Fatal(err)
			}
			got := []string{}
			for _, x := range a.Titles {
				got = append(got, x.Name)
			}
			slices.Sort(got)
			if !slices.Equal(got, c.want) {
				t.Errorf("%s%s: %q, want %q", path, c.q, got, c.want)
			}
		}
	}
}

func TestFoldJoinedLetters(t *testing.T) {
	if got := mediafiles.Fold("Œuvre du Cœur Æon Amélie"); got != "oeuvre du coeur aeon amelie" {
		t.Fatalf("%q", got)
	}
}

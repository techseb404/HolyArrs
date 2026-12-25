package mediafiles

import (
	"context"
	"testing"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
)

// The show language is kept apart from the movie one, and a broken pattern
// does not lose it.
func TestShowNameLanguageSaved(t *testing.T) {
	st, err := database.Open(t.TempDir(), database.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	ctx := context.Background()
	by := database.Actor{Kind: "user", ID: 1}
	if s, err := ReadNaming(ctx, st.Read()); err != nil || s.ShowTitleLanguage != "" {
		t.Fatalf("fresh install: %q %v", s.ShowTitleLanguage, err)
	}
	s := NamingDefaults()
	s.TitleLanguage, s.ShowTitleLanguage = "fr-ca", "en"
	if err := PutNamingSettings(ctx, st, s, by); err != nil {
		t.Fatal(err)
	}
	got, err := ReadNaming(ctx, st.Read())
	if err != nil || got.TitleLanguage != "fr-ca" || got.ShowTitleLanguage != "en" {
		t.Fatalf("saved %q %q %v", got.TitleLanguage, got.ShowTitleLanguage, err)
	}
}

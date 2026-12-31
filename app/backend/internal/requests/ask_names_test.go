package requests

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/HolyArrs/holyarrs/app/backend/internal/metadata"
)

// frNames keeps French names for some titles.
type frNames struct {
	*metadata.Static
	names map[[2]string]string
}

func (f frNames) KeptText(_ context.Context, kind, id, lang string) (metadata.TitleText, bool) {
	n, ok := f.names[[2]string{kind, id}]
	return metadata.TitleText{Name: n}, ok && lang == "fr-ca"
}

// The Requests page names movies and shows in the page's language, waiting or
// in the Library. A title without a kept name, one the user renamed and an
// English page keep the name the ask was made with.
func TestAsksInPageLanguage(t *testing.T) {
	r := showRig(t)
	ctx := context.Background()
	md := r.svc.Metadata.(*metadata.Static)
	md.Movies = append(md.Movies, movie("Paper Garden", 2024, "900011"))
	for _, id := range []string{"900011", "900002", "900003"} {
		if _, err := r.svc.Ask(ctx, r.ana, id); err != nil {
			t.Fatal(err)
		}
	}
	show, err := r.svc.AskShow(ctx, r.ana, "tmdb:100", nil)
	if err != nil {
		t.Fatal(err)
	}
	if show.Ask, err = r.svc.Approve(ctx, show.Ask.ID, r.luis, ApproveOptions{}); err != nil {
		t.Fatal(err)
	}
	r.svc.Metadata = frNames{md, map[[2]string]string{
		{"movie", "900011"}: "Film un", {"movie", "900002"}: "Film deux", {"show", "100"}: "Série du labo"}}
	m := http.NewServeMux()
	(&AskHandlers{Svc: r.svc, Store: r.st, Person: func(*http.Request) Person { return r.luis }}).Routes(m)
	names := func(lang string) map[string]string {
		t.Helper()
		req := httptest.NewRequest("GET", "/api/v1/asks", nil)
		req.Header.Set("X-HolyArrs-Language", lang)
		rec := httptest.NewRecorder()
		m.ServeHTTP(rec, req)
		var out struct{ Asks []View }
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || len(out.Asks) != 4 {
			t.Fatalf("%d %v %s", rec.Code, err, rec.Body)
		}
		got := map[string]string{}
		for _, v := range out.Asks {
			got[v.TMDBID] = v.Name
		}
		return got
	}
	en, fr := names("en"), names("fr-CA")
	if fr["900011"] != "Film un" || fr["900002"] != "Film deux" || fr["100"] != "Série du labo" {
		t.Fatalf("French page: %v", fr)
	}
	if fr["900003"] != en["900003"] || en["900011"] == "Film un" || en["900003"] == "" {
		t.Fatalf("names without a French one: %v, English page %v", fr, en)
	}
	if err := r.st.Write(ctx, func(tx *sql.Tx) error {
		_, err := tx.Exec("UPDATE titles SET custom_name = 'Mine' WHERE id = ?", *show.Ask.TitleID)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if got := names("fr-CA")["100"]; got != en["100"] {
		t.Fatalf("a renamed show reads %q, want %q", got, en["100"])
	}
}

package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/metadata"
)

// readerTMDB has a movie with trailers in English and in both kinds of
// French (21), one with English ones only (22), one whose French list
// cannot be read (23) and one whose Canadian list alone cannot (24).
func readerTMDB(t *testing.T) metadata.Provider {
	t.Helper()
	const english = `{"key":"english0001","name":"Trailer","site":"YouTube","type":"Trailer","official":true,"iso_639_1":"en","iso_3166_1":"US"}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		videos := english
		include, lang := r.URL.Query().Get("include_video_language"), r.URL.Query().Get("language")
		switch {
		case strings.Contains(include, "-") || (r.URL.Path == "/3/movie/23" && include != ""):
			w.WriteHeader(http.StatusBadRequest)
			return
		case r.URL.Path == "/3/movie/24" && include == "" && lang != "":
			// The region's read alone fails.
			w.WriteHeader(http.StatusBadRequest)
			return
		case r.URL.Path == "/3/movie/22" && lang != "":
			videos = ""
		case include == "fr":
			// A plain "fr" is France's French alone.
			videos = `{"key":"france00001","name":"VF","site":"YouTube","type":"Trailer","official":true,"iso_639_1":"fr","iso_3166_1":"FR"}`
		case lang == "fr-CA":
			videos = `{"key":"quebec00001","name":"VFQ","site":"YouTube","type":"Trailer","official":true,"iso_639_1":"fr","iso_3166_1":"CA"}`
		}
		_, _ = w.Write([]byte(`{"id":21,"title":"M","videos":{"results":[` + videos + `]}}`))
	}))
	t.Cleanup(srv.Close)
	return &metadata.TMDB{BaseURL: srv.URL + "/3", Access: func(context.Context) (string, error) { return "fake-read-value", nil }, Gap: time.Millisecond}
}

// The trailer that plays is the one the title page puts first, in the
// language and region the app is shown in.
func TestTrailerPlaysThePagesFirst(t *testing.T) {
	yt := fakeReader(t, "ok", "english0001", "france00001", "quebec00001", "serverPick1")
	p := readerTMDB(t)
	_, st := trDiscoverRig(t, p)
	picked := "english0001"
	var pickLang string
	a := buildHandlers(services{Store: st, Metadata: p, Version: "test", TrailerPick: func(_ context.Context, _, _, lang string) (string, error) {
		pickLang = lang
		return picked, nil
	}})
	srv := httptest.NewServer(a.Handler())
	t.Cleanup(srv.Close)
	plays := func(id, lang string) string {
		t.Helper()
		if _, err := a.Trailers().ResolveTitle(context.Background(), "movie", id, lang); err != nil {
			t.Fatalf("%s %s: %v", id, lang, err)
		}
		var s metadata.TrailerStream
		_ = json.Unmarshal(trDo(t, "GET", srv.URL+"/api/v1/trailer/movie/"+id+"?language="+lang, "", 200), &s)
		return s.Key
	}
	if k := plays("21", "fr-ca"); k != "quebec00001" {
		t.Errorf("Canadian French plays %s", k)
	}
	if k := plays("21", "fr"); k != "france00001" {
		t.Errorf("French plays %s", k)
	}
	if k := plays("21", "en"); k != "english0001" {
		t.Errorf("English plays %s", k)
	}
	if k := plays("24", "fr-ca"); k != "france00001" {
		t.Errorf("the region cannot be read: %s", k)
	}
	picked = "serverPick1"
	if k := plays("22", "fr-ca"); k != "serverPick1" || pickLang != "fr" {
		t.Errorf("a trailer only the metadata server knows: %s, asked in %q", k, pickLang)
	}
	if k := plays("23", "fr-ca"); k != "serverPick1" {
		t.Errorf("list not read: %s", k)
	}
	if k := a.Trailers().KnownKey(context.Background(), "movie", "23", "fr-ca"); k != "" {
		t.Errorf("a pick made without the reader's list is kept: %s", k)
	}
	// The page lists another first than the one kept: the kept one follows.
	a.Trailers().KeepKey(context.Background(), "movie", "21", "fr-ca", "france00001")
	trDo(t, "GET", srv.URL+"/api/v1/metadata/movie/21", "", 200)
	if k := a.Trailers().KnownKey(context.Background(), "movie", "21", "fr-ca"); k != "france00001" {
		t.Errorf("an English page changed the French trailer to %s", k)
	}
	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/metadata/movie/21", http.NoBody)
	req.Header.Set("X-HolyArrs-Language", "fr-ca")
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if k := a.Trailers().KnownKey(context.Background(), "movie", "21", "fr-ca"); k != "quebec00001" {
		t.Errorf("kept %s after the page (%d)", k, resp.StatusCode)
	}
	// A preview does not go on playing the stream of the old pick.
	old := metadata.TrailerStream{Type: "mp4", URL: "https://rr1.googlevideo.com/videoplayback?itag=18", ExpiresAt: time.Now().Add(5 * time.Hour), Key: "france00001"}
	a.Trailers().KeepKey(context.Background(), "movie", "21", "fr-ca", "france00001")
	a.Trailers().KeepStream(context.Background(), "movie|21|fr-ca", old, time.Now())
	resp, err = srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	var miss struct{ Key string }
	_ = json.Unmarshal(trDo(t, "GET", srv.URL+"/api/v1/trailer/movie/21?language=fr-ca", "", 404), &miss)
	if miss.Key != "quebec00001" {
		t.Errorf("the preview falls back to %q", miss.Key)
	}
	if k := plays("21", "fr-ca"); k != "quebec00001" {
		t.Errorf("the preview plays %s after the page", k)
	}
	// The region's trailer will not play: the next in the reader's language.
	yt.set("quebec00001", "unavailable")
	if _, err := a.Trailers().LookupShared(metadata.Renewing(context.Background()), "movie", "21", "fr-ca"); err != nil {
		t.Fatal(err)
	}
	if e, _ := a.Trailers().Kept(context.Background(), "movie|21|fr-ca", time.Now()); e.Stream.Key != "france00001" {
		t.Errorf("next trailer %s", e.Stream.Key)
	}
}

func TestTrailerLanguageFollowsTheApp(t *testing.T) {
	for _, c := range []struct{ query, app, want string }{
		{"fr-ca", "", "fr-ca"}, {"", "fr-ca", "fr-ca"}, {"", "en", "de"}, {"", "|x", "de"}, {"fr", "en", "fr"},
	} {
		r := httptest.NewRequest("GET", "/x?language="+c.query, nil)
		r.Header.Set("X-HolyArrs-Language", c.app)
		r.Header.Set("Accept-Language", "de-DE")
		if got := metadata.TrailerLanguage(r); got != c.want {
			t.Errorf("%+v: %s", c, got)
		}
	}
	for l, want := range map[string]bool{"fr-ca": true, "de": true, "fil": true, "de-DE": false, "|x": false} {
		if metadata.ValidTrailerLanguage(l) != want {
			t.Errorf("%s: want %v", l, want)
		}
	}
}

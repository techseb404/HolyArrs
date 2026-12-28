package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/metadata"
)

// route: POST /api/v1/releases/audio
// route: GET /api/v1/releases/audio/{tmdb}
//
// In the whole app a movie TMDB knows gets as far as the Sources (there are
// none here), and one it does not know is not found.
func TestAudioCheckFindsTheMovie(t *testing.T) {
	tmdb := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/3/movie/31" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write([]byte(`{"id":31,"title":"M31","original_language":"en","release_date":"2024-02-27"}`))
	}))
	t.Cleanup(tmdb.Close)
	srv, _ := trDiscoverRig(t, &metadata.TMDB{BaseURL: tmdb.URL + "/3", Access: func(context.Context) (string, error) { return "fake-read-value", nil }, Gap: time.Millisecond})
	url := srv.URL + "/api/v1/releases/audio"
	if b := trDo(t, "GET", url+"/31", "", http.StatusOK); !strings.Contains(string(b), `"state":"none"`) {
		t.Errorf("%s", b)
	}
	if b := trDo(t, "POST", url, `{"tmdb":31}`, http.StatusConflict); !strings.Contains(string(b), "No Indexer") {
		t.Errorf("%s", b)
	}
	trDo(t, "POST", url, `{"tmdb":32}`, http.StatusNotFound)
}

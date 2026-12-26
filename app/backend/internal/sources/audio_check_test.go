package sources

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/jobs"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/parts"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/webserver"
	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
	"github.com/HolyArrs/holyarrs/app/backend/internal/metadata"
)

func TestCountAudio(t *testing.T) {
	view := func(name string, langs ...string) ReleaseView {
		return ReleaseView{Name: name, Read: &ReleaseRead{Languages: langs}}
	}
	wrong := view("Dune.1984.VFQ.1080p-A", "fr")
	wrong.Reasons = []Reason{{Code: "match.none", Effect: "fail"}}
	refused := view("Dune.2021.VFF.HDCAM-A", "fr")
	refused.Reasons = []Reason{{Code: "hard.never", Effect: "fail"}}
	a := countAudio([]ReleaseView{
		view("Dune.2021.MULTi.VFQ.1080p.WEB-A", "fr"), view("Dune.2021.MULTi.VF2.1080p.WEB-A", "fr"), view("Dune.2021.FRENCH.720p-A", "fr"), refused, wrong,
		view("Dune.2021.MULTi.1080p.WEB-A"), view("Dune.2021.1080p.WEB-A"), view("Dune.2021.VOSTFR.1080p.WEB-A"), view("Dune.2021.LATINO.1080p-A", "es"),
	}, time.Now())
	if a.Total != 8 || a.Several != 1 || a.Unnamed != 2 || len(a.Languages) != 2 {
		t.Fatalf("%+v", a)
	}
	fr, es := a.Languages[0], a.Languages[1]
	if fr.Language != "fr" || fr.Count != 4 || fr.Regions["fr-CA"] != 2 || fr.Regions["fr-FR"] != 2 {
		t.Errorf("French %+v", fr)
	}
	if es.Language != "es" || es.Count != 1 || es.Regions["es-419"] != 1 {
		t.Errorf("Spanish %+v", es)
	}
}

func TestAudioChecksPerPerson(t *testing.T) {
	var c audioChecks
	now := time.Now()
	for i := range audioPerHour {
		if !c.mayStart(7, now) {
			t.Fatalf("check %d refused", i)
		}
	}
	if c.mayStart(7, now) || !c.mayStart(8, now) || !c.mayStart(7, now.Add(time.Hour)) {
		t.Error("the limit is per person and per hour")
	}
}

// audioTMDB is HolyArrs' own TMDB client on a stand-in TMDB that has one
// movie, so the check looks movies up the way the app does.
func audioTMDB(t *testing.T) metadata.Provider {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/3/movie/693134" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write([]byte(`{"id":693134,"imdb_id":"tt15239678","title":"Dune: Part Two","original_title":"Dune: Part Two","original_language":"en","release_date":"2024-02-27"}`))
	}))
	t.Cleanup(srv.Close)
	return &metadata.TMDB{BaseURL: srv.URL + "/3", Access: func(context.Context) (string, error) { return "fake-read-value", nil }, Gap: time.Millisecond}
}

// Someone who may only ask gets counts, never a release name; the Sources are
// asked by the movie's name in their language too, and once per six hours.
func TestAudioCheck_Route(t *testing.T) {
	old := mediafiles.TitleNamer
	t.Cleanup(func() { mediafiles.TitleNamer = old })
	mediafiles.TitleNamer = func(_, _, lang string) string { return map[string]string{"fr": "Dune : Deuxième partie"}[lang] }
	var mu sync.Mutex
	var asked []string
	french := `<item><title>Dune.Deuxieme.Partie.2024.VFQ.1080p.WEB.H264-FR</title><guid>fr1</guid>
<enclosure url="http://src/fr.torrent" length="29588180" type="application/x-bittorrent"/></item></channel>`
	src := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("t") == "caps" {
			_, _ = w.Write([]byte(`<caps><searching><search available="yes"/><movie-search available="yes" supportedParams="q"/></searching></caps>`))
			return
		}
		q := r.URL.Query().Get("q")
		mu.Lock()
		asked = append(asked, q)
		mu.Unlock()
		if strings.Contains(strings.ToLower(q), "partie") {
			_, _ = w.Write([]byte(strings.Replace(duneFeed, "</channel>", french, 1)))
			return
		}
		_, _ = w.Write([]byte(duneFeed))
	}))
	t.Cleanup(src.Close)
	f := seed(t, src.URL)
	q := jobs.New(f.s, jobs.Options{Workers: 1, PollInterval: 5 * time.Millisecond})
	sr := &Searcher{Store: f.s, Queue: q}
	sr.Register(q)
	if err := q.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(q.Stop)
	allowed := true
	h := &Handlers{Store: f.s, Queue: q, Search: func() *Searcher { return sr }, Catalog: rigCatalog{}, OldApps: rigOldApps{}, Metadata: audioTMDB(t),
		PartOn: func(parts.Part) bool { return true }, MovieAllowed: func(*http.Request, metadata.Movie) bool { return allowed }}
	rt := webserver.NewRouter()
	h.Routes(rt)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set("X-HolyArrs-Language", "fr-ca")
		rt.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	url := srv.URL + "/api/v1/releases/audio"

	do(t, "GET", url+"/1", "", http.StatusNotFound)
	do(t, "GET", url+"/x", "", http.StatusBadRequest)
	allowed = false
	do(t, "POST", url, `{"tmdb":693134}`, http.StatusForbidden)
	allowed = true
	if b := do(t, "GET", url+"/693134", "", 200); !strings.Contains(string(b), `"state":"none"`) {
		t.Fatalf("before a check: %s", b)
	}
	do(t, "POST", url, `{"tmdb":693134}`, http.StatusAccepted)
	var a audioAnswer
	var body []byte
	for end := time.Now().Add(8 * time.Second); time.Now().Before(end) && a.State != "done"; time.Sleep(20 * time.Millisecond) {
		body = do(t, "GET", url+"/693134", "", 200)
		if err := json.Unmarshal(body, &a); err != nil {
			t.Fatal(err)
		}
	}
	if a.State != "done" || a.Total != 4 || a.Unnamed != 3 || len(a.Languages) != 1 || a.Languages[0].Regions["fr-CA"] != 1 {
		t.Fatalf("%s (asked %q)", body, asked)
	}
	if strings.Contains(string(body), "Dune") {
		t.Errorf("a release name is in the answer: %s", body)
	}
	n := len(asked)
	do(t, "POST", url, `{"tmdb":693134}`, http.StatusOK)
	if len(asked) != n {
		t.Error("the Sources were asked again while the answer is kept")
	}
}

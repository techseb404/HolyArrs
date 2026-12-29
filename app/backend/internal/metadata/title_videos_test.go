package metadata

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func videoKeys(vs []DetailVideo) string {
	var out []string
	for _, v := range vs {
		out = append(out, v.Key)
	}
	return strings.Join(out, " ")
}

func TestTitleVideosReaderRegionFirst(t *testing.T) {
	var asked []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.URL.Path+" "+r.URL.Query().Get("append_to_response")+" "+r.URL.Query().Get("language")+" "+r.URL.Query().Get("include_video_language"))
		_, _ = w.Write([]byte(`{"videos":{"results":[
			{"key":"english001","name":"Official Trailer","site":"YouTube","type":"Trailer","official":true,"iso_639_1":"en","iso_3166_1":"US"},
			{"key":"france0001","name":"Bande-annonce VF","site":"YouTube","type":"Trailer","official":true,"iso_639_1":"fr","iso_3166_1":"FR"},
			{"key":"teaserCA01","name":"Aperçu","site":"YouTube","type":"Teaser","official":true,"iso_639_1":"fr","iso_3166_1":"CA"},
			{"key":"quebec0001","name":"Bande-annonce","site":"YouTube","type":"Trailer","official":false,"iso_639_1":"fr","iso_3166_1":"CA"},
			{"key":"clip000001","name":"Extrait","site":"YouTube","type":"Clip","iso_639_1":"fr","iso_3166_1":"CA"},
			{"key":"vimeo00001","name":"Autre","site":"Vimeo","type":"Trailer","iso_639_1":"fr","iso_3166_1":"CA"}]}}`))
	}))
	defer srv.Close()
	md := newTMDB(srv, fakeCred)
	got, err := md.TitleVideos(context.Background(), "show", "12", "fr-CA")
	if err != nil {
		t.Fatal(err)
	}
	if len(asked) != 2 || !strings.HasSuffix(asked[0], "/tv/12 videos fr-CA fr") || !strings.HasSuffix(asked[1], "/tv/12 videos fr-CA ") {
		t.Errorf("asked %q", asked)
	}
	if k := videoKeys(got); k != "quebec0001 france0001 teaserCA01" {
		t.Errorf("order %q", k)
	}
	if got[0].Name != "Bande-annonce" || got[0].Country != "CA" {
		t.Errorf("first %+v", got[0])
	}
	if got, _ := md.TitleVideos(context.Background(), "movie", "12", "fr"); videoKeys(got) != "france0001 quebec0001 teaserCA01" {
		t.Errorf("a reader in France: %q", videoKeys(got))
	}
}

func TestWithReaderVideos(t *testing.T) {
	own := []DetailVideo{{Key: "a"}, {Key: "b"}}
	if k := videoKeys(WithReaderVideos(own, []DetailVideo{{Key: "b"}, {Key: "c"}})); k != "a b c" {
		t.Errorf("%q", k)
	}
	if n := len(WithReaderVideos(own, make([]DetailVideo, 0, 1))); n != 2 {
		t.Errorf("%d videos", n)
	}
}

func TestTitleVideosSubtitledLast(t *testing.T) {
	original := "en"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"original_language":"` + original + `","videos":{"results":[
			{"key":"vost000001","name":"Scrooge - Bande-annonce VOST [Au cinéma]","site":"YouTube","type":"Trailer","official":true,"iso_639_1":"fr","iso_3166_1":"CA"},
			{"key":"teaser0001","name":"Teaser VF","site":"YouTube","type":"Teaser","official":true,"iso_639_1":"fr","iso_3166_1":"CA"},
			{"key":"france0001","name":"Scrooge - Bande-annonce VF","site":"YouTube","type":"Trailer","official":false,"iso_639_1":"fr","iso_3166_1":"FR"}]}}`))
	}))
	defer srv.Close()
	md := newTMDB(srv, fakeCred)
	got, err := md.TitleVideos(context.Background(), "movie", "12", "fr-CA")
	if err != nil {
		t.Fatal(err)
	}
	if k := videoKeys(got); k != "france0001 vost000001 teaser0001" {
		t.Errorf("order %q", k)
	}
	if got[0].Subtitled || !got[1].Subtitled || got[2].Subtitled {
		t.Errorf("subtitled %+v", got)
	}
	// A film made in French speaks it in its original version.
	original = "fr"
	got, err = md.TitleVideos(context.Background(), "movie", "13", "fr-CA")
	if err != nil {
		t.Fatal(err)
	}
	if k := videoKeys(got); k != "vost000001 france0001 teaser0001" || got[0].Subtitled {
		t.Errorf("made in French: %q %+v", k, got)
	}
}

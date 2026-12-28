package discover

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sync/atomic"
	"testing"

	"github.com/HolyArrs/holyarrs/app/backend/internal/metadata"
)

// videoDiscover is a discover surface with one English trailer and the
// reader's own.
type videoDiscover struct {
	*metadata.Static
	own []metadata.DetailVideo
	err error
}

func (d videoDiscover) Discover(context.Context, string, string, string, string) ([]metadata.DiscoverItem, error) {
	return nil, nil
}

func (d videoDiscover) Details(context.Context, string, string) (metadata.Details, error) {
	return metadata.Details{Videos: []metadata.DetailVideo{{Key: "english001", Name: "Official Trailer", Type: "Trailer", Language: "en"}}}, nil
}

func (d videoDiscover) TitleVideos(context.Context, string, string, string) ([]metadata.DetailVideo, error) {
	return d.own, d.err
}

func TestDetailsListTheReadersTrailersFirst(t *testing.T) {
	own := []metadata.DetailVideo{{Key: "quebec0001", Name: "Bande-annonce", Type: "Trailer", Language: "fr", Country: "CA"}}
	for _, c := range []struct {
		name, lang string
		err        error
		want       []string
	}{
		{"reader's own first", "fr-ca", nil, []string{"quebec0001", "english001"}},
		{"English page", "en", nil, []string{"english001"}},
		{"English list when the read fails", "fr-ca", errors.New("down"), []string{"english001"}},
	} {
		var calls atomic.Int32
		srv, h, _ := detailsRig(t, nil, &calls)
		h.Metadata = videoDiscover{&metadata.Static{}, own, c.err}
		req, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/metadata/movie/438631", http.NoBody)
		req.Header.Set("Accept-Language", c.lang)
		resp, err := srv.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		var page struct {
			Videos []metadata.DetailVideo `json:"videos"`
		}
		err = json.NewDecoder(resp.Body).Decode(&page)
		_ = resp.Body.Close()
		if err != nil || len(page.Videos) != len(c.want) {
			t.Fatalf("%s: %v %+v", c.name, err, page.Videos)
		}
		for i, k := range c.want {
			if page.Videos[i].Key != k {
				t.Errorf("%s: video %d is %s, want %s", c.name, i, page.Videos[i].Key, k)
			}
		}
	}
}

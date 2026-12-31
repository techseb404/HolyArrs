package requests

import (
	"context"
	"strconv"
	"testing"

	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/library"
)

// A copy an approval adds to a movie already in the Library is searched at
// once, a 4K one beside the plain copy and a plain one beside the 4K copy,
// unless "Search when approved" is off.
func TestCopyAddedToAMovieIsSearched(t *testing.T) {
	for _, c := range []struct {
		name          string
		mainFourK, on bool
	}{{"4K beside plain", false, true}, {"plain beside 4K", true, true}, {"search off", true, false}} {
		t.Run(c.name, func(t *testing.T) {
			r := newRig(t)
			ctx := context.Background()
			set, err := ReadSettings(ctx, r.st.Read())
			if err != nil {
				t.Fatal(err)
			}
			set.SearchOnApprove = c.on
			if err := SaveSettings(ctx, r.st, set, domain.System); err != nil {
				t.Fatal(err)
			}
			m, err := r.svc.Metadata.Movie(ctx, "tmdb:900002")
			if err != nil {
				t.Fatal(err)
			}
			tid, _, err := r.svc.Library.Add(ctx, m, library.AddOptions{MainFourK: c.mainFourK}, domain.System)
			if err != nil {
				t.Fatal(err)
			}
			ask := r.svc.Ask4K
			if c.mainFourK {
				ask = r.svc.Ask
			}
			res, err := ask(ctx, r.ana, "900002")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := r.svc.Approve(ctx, res.Ask.ID, r.luis, ApproveOptions{}); err != nil {
				t.Fatal(err)
			}
			if got := copies(t, r, tid); len(got) != 2 {
				t.Fatalf("copies %+v", got)
			}
			n, want := 0, 0
			if c.on {
				want = 1
			}
			if err := r.st.Read().QueryRow("SELECT count(*) FROM jobs WHERE dedupe_key = ?", "scan_then_search:"+strconv.FormatInt(tid, 10)).Scan(&n); err != nil || n != want {
				t.Fatalf("%d searches queued, want %d (%v)", n, want, err)
			}
		})
	}
}

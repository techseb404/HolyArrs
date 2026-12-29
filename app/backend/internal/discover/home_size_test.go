package discover

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
	"github.com/HolyArrs/holyarrs/app/backend/internal/metadata"
)

// A second copy takes disk space, so it is in the size, but it is the same
// movie or episode, so the counts stay those of the main copy.
func TestHomeSizeCountsEveryCopy(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := homeStore(t)
	err := s.Write(ctx, func(tx *sql.Tx) error {
		ins := func(table string, v any) error { _, err := database.Insert(tx, table, v, domain.System); return err }
		n := 0
		for _, kind := range []string{"movie", "show"} {
			m := mediafiles.Title{Kind: kind, Name: kind, SortName: kind, MetadataSource: "tmdb", WhyAdded: "by_hand", State: "active", NewPartsPolicy: "all", ReleaseGate: "released", GateDriver: "none", Status: "released"}
			if err := ins("titles", &m); err != nil {
				return err
			}
			itemKind, items := "movie", []int64{0}
			if kind == "show" {
				itemKind, items = "episode", []int64{0, 0}
			}
			for i := range items {
				it := mediafiles.Item{TitleID: m.ID, Kind: itemKind, KeepUpToDate: true}
				if err := ins("items", &it); err != nil {
					return err
				}
				items[i] = it.ID
			}
			for i, c := range []struct {
				label, state string
				size         int64
			}{{"Main", "present", 100}, {"4K", "present", 1000}, {"Old", "replaced", 10000}} {
				v := mediafiles.Version{TitleID: m.ID, Label: c.label, IsMain: i == 0, LibraryFolderID: 1, PickRulesID: 1, FolderName: kind + c.label}
				if err := ins("versions", &v); err != nil {
					return err
				}
				n++
				f := mediafiles.File{VersionID: v.ID, RelativePath: fmt.Sprintf("f%d.mkv", n), Size: c.size, AddedAt: time.Now(), Origin: "imported", PlacedBy: "move", Role: "main", State: c.state}
				if err := ins("files", &f); err != nil {
					return err
				}
				// Both episodes of the show are in one file.
				for _, id := range items {
					if err := ins("slots", &mediafiles.Slot{ItemID: id, VersionID: v.ID, State: "in_library", FileID: &f.ID}); err != nil {
						return err
					}
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	where, args := homeWhere([]string{"movie", "show"}, metadata.View{})
	got, err := homeLibraryCounts(ctx, s.Read(), where, args, time.Now(), []string{"movie", "show"})
	if err != nil {
		t.Fatal(err)
	}
	if g := got["movie"]; g.Titles != 1 || g.Items != 1 || g.OnDisk != 1 || g.Size != 1100 {
		t.Errorf("movie %+v, want one movie on disk and 1100 bytes", g)
	}
	if g := got["show"]; g.Titles != 1 || g.Items != 2 || g.OnDisk != 2 || g.Size != 1100 {
		t.Errorf("show %+v, want two episodes on disk and 1100 bytes", g)
	}
}

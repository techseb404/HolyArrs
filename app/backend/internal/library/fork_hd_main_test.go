package library

import (
	"context"
	"database/sql"
	"testing"

	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
)

func TestSortCopies(t *testing.T) {
	ctx := context.Background()
	svc, s, _, id := renameWorld(t)
	old := versionsOf(t, s, id)[0]
	uhd := presetID(t, s, mediafiles.FourKName)
	rules := func(_ string, on int64) (int64, bool) { return uhd, on == old.PickRulesID }
	holdFile(t, s, old.ID, 0, "2160p")
	if n, err := svc.SortCopies(ctx, rules); n != (Sorted{1, 1, 0, 0}) || err != nil {
		t.Fatalf("4K only: %+v %v", n, err)
	}
	if vs := versionsOf(t, s, id); vs[0].Label != "4K" || !vs[0].FourK || !vs[0].IsMain || vs[0].PickRulesID != uhd {
		t.Fatalf("4K only: %+v", vs)
	}
	hd := addFolder(t, s)
	if _, err := AddVersion(ctx, s, id, VersionInput{Label: PlainCopyLabel, LibraryFolderID: hd.ID, PickRulesID: presetID(t, s, mediafiles.GoodEverydayName)}, nil, now, domain.System); err != nil {
		t.Fatal(err)
	}
	// An HD copy without a file does not take over: the movie would look missing.
	if n, err := svc.SortCopies(ctx, rules); n != (Sorted{}) || err != nil {
		t.Fatalf("HD wanted: %+v %v", n, err)
	}
	holdFile(t, s, versionsOf(t, s, id)[1].ID, 1080, "1080p")
	if n, err := svc.SortCopies(ctx, rules); n != (Sorted{0, 0, 1, 0}) || err != nil {
		t.Fatalf("HD there: %+v %v", n, err)
	}
	vs := versionsOf(t, s, id)
	if vs[0].IsMain || vs[0].Label != "4K" || !vs[0].FourK || !vs[1].IsMain || vs[1].Label != "HD" || vs[1].FourK ||
		vs[0].FolderName != old.FolderName || vs[0].LibraryFolderID != old.LibraryFolderID || vs[0].PickRulesID != uhd {
		t.Fatalf("HD there: %+v", vs)
	}
	if n, err := svc.SortCopies(ctx, rules); n != (Sorted{}) || err != nil {
		t.Fatalf("again: %+v %v", n, err)
	}
}

// Rules picked for the 4K copy that take 4K stay, and so does everything
// when no 4K quality is set up.
func TestSortCopiesKeepsChosenRules(t *testing.T) {
	ctx := context.Background()
	svc, s, _, id := renameWorld(t)
	holdFile(t, s, versionsOf(t, s, id)[0].ID, 0, "2160p")
	was := versionsOf(t, s, id)[0].PickRulesID
	if n, err := svc.SortCopies(ctx, func(string, int64) (int64, bool) { return 0, true }); n != (Sorted{1, 0, 0, 0}) || err != nil || versionsOf(t, s, id)[0].PickRulesID != was {
		t.Fatalf("none set up: %+v %v", n, err)
	}
	best := presetID(t, s, mediafiles.BestName)
	if _, err := svc.Edit(ctx, id, TitleChange{PickRulesID: &best}, false, domain.System); err != nil {
		t.Fatal(err)
	}
	uhd := presetID(t, s, mediafiles.FourKName)
	if n, err := svc.SortCopies(ctx, func(string, int64) (int64, bool) { return uhd, false }); n != (Sorted{}) || err != nil || versionsOf(t, s, id)[0].PickRulesID != best {
		t.Fatalf("chosen: %+v %v", n, err)
	}
}

func TestCopiesNamedByQuality(t *testing.T) {
	ctx := context.Background()
	none := func(string, int64) (int64, bool) { return 0, false }
	for _, c := range []struct {
		was, rules, read string
		named            int
		want             string
	}{
		{"Main", mediafiles.GoodEverydayName, "1080p", 0, "HD"},
		{"Main", mediafiles.GoodEverydayName, "", 720, "HD"},
		{"HD", mediafiles.GoodEverydayName, "480p", 0, "SD"},
		{"SD", mediafiles.GoodEverydayName, "1080p", 0, "HD"},
		{"Main", mediafiles.GoodEverydayName, "none", 0, "HD"}, // still wanted
		{"Main", mediafiles.BestName, "none", 0, "Main"},       // may become 4K
		{"HD - Moumoute", mediafiles.GoodEverydayName, "480p", 0, "HD - Moumoute"},
	} {
		svc, s, _, id := renameWorld(t)
		pr := presetID(t, s, c.rules)
		if _, err := svc.Edit(ctx, id, TitleChange{PickRulesID: &pr}, false, domain.System); err != nil {
			t.Fatal(err)
		}
		v := versionsOf(t, s, id)[0]
		if err := s.Write(ctx, func(tx *sql.Tx) error { return mediafiles.NameCopy(ctx, tx, v.ID, c.was, ActorText(domain.System)) }); err != nil {
			t.Fatal(err)
		}
		if c.read != "none" {
			holdFile(t, s, v.ID, c.named, c.read)
		}
		if _, err := svc.SortCopies(ctx, none); err != nil {
			t.Fatal(err)
		}
		if got := versionsOf(t, s, id)[0].Label; got != c.want {
			t.Errorf("%+v: named %q", c, got)
		}
		if n, err := svc.SortCopies(ctx, none); n != (Sorted{}) || err != nil {
			t.Errorf("%+v again: %+v %v", c, n, err)
		}
	}
}

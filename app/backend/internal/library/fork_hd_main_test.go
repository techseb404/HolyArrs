package library

import (
	"context"
	"testing"

	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
)

func TestSortCopies(t *testing.T) {
	ctx := context.Background()
	svc, s, _, id := renameWorld(t)
	old := versionsOf(t, s, id)[0]
	holdFile(t, s, old.ID, 0, "2160p")
	if m, n, err := svc.SortCopies(ctx); m != 1 || n != 0 || err != nil {
		t.Fatalf("4K only: %d %d %v", m, n, err)
	}
	if vs := versionsOf(t, s, id); vs[0].Label != "4K" || !vs[0].FourK || !vs[0].IsMain {
		t.Fatalf("4K only: %+v", vs)
	}
	hd := addFolder(t, s)
	if _, err := AddVersion(ctx, s, id, VersionInput{Label: PlainCopyLabel, LibraryFolderID: hd.ID, PickRulesID: presetID(t, s, mediafiles.GoodEverydayName)}, nil, now, domain.System); err != nil {
		t.Fatal(err)
	}
	// An HD copy without a file does not take over: the movie would look missing.
	if m, n, err := svc.SortCopies(ctx); m != 0 || n != 0 || err != nil {
		t.Fatalf("HD wanted: %d %d %v", m, n, err)
	}
	holdFile(t, s, versionsOf(t, s, id)[1].ID, 1080, "1080p")
	if m, n, err := svc.SortCopies(ctx); m != 0 || n != 1 || err != nil {
		t.Fatalf("HD there: %d %d %v", m, n, err)
	}
	vs := versionsOf(t, s, id)
	if vs[0].IsMain || vs[0].Label != "4K" || !vs[0].FourK || !vs[1].IsMain || vs[1].Label != "Main" || vs[1].FourK ||
		vs[0].FolderName != old.FolderName || vs[0].LibraryFolderID != old.LibraryFolderID || vs[0].PickRulesID != old.PickRulesID {
		t.Fatalf("HD there: %+v", vs)
	}
	if m, n, err := svc.SortCopies(ctx); m != 0 || n != 0 || err != nil {
		t.Fatalf("again: %d %d %v", m, n, err)
	}
}

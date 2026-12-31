package library

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
)

// holdFile gives a Version's Slot a file of that picture height.
func holdFile(t *testing.T, s *database.Store, versionID int64, named int, read string) {
	t.Helper()
	err := s.Write(context.Background(), func(tx *sql.Tx) error {
		info := map[string]any{}
		if read != "" {
			info["resolution"] = read
		}
		f := mediafiles.File{VersionID: versionID, RelativePath: fmt.Sprintf("held%d.mkv", versionID), Size: 1, AddedAt: time.Now(), Quality: mediafiles.Quality{Resolution: named},
			Languages: []string{}, MediaInfo: info, Origin: "adopted", PlacedBy: "none", Role: "main", State: "present"}
		if _, err := database.Insert(tx, "files", &f, domain.System); err != nil {
			return err
		}
		_, err := tx.Exec("UPDATE slots SET file_id = ?, state = 'in_library' WHERE version_id = ?", f.ID, versionID)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

// A copy whose file is 4K is the title's 4K copy, whatever its Pick rules.
func TestMarkFourKCopies(t *testing.T) {
	ctx := context.Background()
	for _, c := range []struct {
		name  string
		named int
		read  string
		want  bool
	}{
		{"read as 4K", 0, "2160p", true},
		{"named 4K, not read", 2160, "", true},
		{"named 4K, read as 1080p", 2160, "1080p", false},
		{"1080p", 1080, "1080p", false},
	} {
		svc, s, _, id := renameWorld(t)
		was := versionsOf(t, s, id)[0]
		holdFile(t, s, was.ID, c.named, c.read)
		n, err := svc.MarkFourKCopies(ctx, 0, domain.System)
		if err != nil {
			t.Fatal(err)
		}
		v := versionsOf(t, s, id)[0]
		label := "Main"
		if c.want {
			label = "4K"
		}
		if v.FourK != c.want || (n == 1) != c.want || v.Label != label || !v.IsMain || v.PickRulesID != was.PickRulesID || v.FolderName != was.FolderName {
			t.Errorf("%s: marked %d, %+v", c.name, n, v)
		}
		if n, err := svc.MarkFourKCopies(ctx, id, domain.System); n != 0 || err != nil {
			t.Errorf("%s again: %d %v", c.name, n, err)
		}
	}
	// No file yet: nothing says what it is.
	svc, _, _, _ := renameWorld(t)
	if n, err := svc.MarkFourKCopies(ctx, 0, domain.System); n != 0 || err != nil {
		t.Errorf("no file: %d %v", n, err)
	}
}

// Two 4K files: the main copy stays the plain one.
func TestMarkFourKCopiesKeepsMainPlain(t *testing.T) {
	ctx := context.Background()
	svc, s, _, id := renameWorld(t)
	other := addFolder(t, s)
	if _, err := AddVersion(ctx, s, id, VersionInput{Label: "Films UHD", LibraryFolderID: other.ID, PickRulesID: presetID(t, s, mediafiles.GoodEverydayName)}, nil, now, domain.System); err != nil {
		t.Fatal(err)
	}
	for _, v := range versionsOf(t, s, id) {
		holdFile(t, s, v.ID, 2160, "")
	}
	if n, err := svc.MarkFourKCopies(ctx, id, domain.System); n != 1 || err != nil {
		t.Fatalf("%d %v", n, err)
	}
	if vs := versionsOf(t, s, id); vs[0].FourK || vs[0].Label != "Main" || !vs[1].FourK || vs[1].Label != "4K" {
		t.Errorf("%+v", vs)
	}
}

// A folder of 4K files on Pick rules not named 4K comes in as the 4K copy.
func TestAdoptMarksFourK(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	hd := addFolder(t, s)
	uhd, err := AddFolder(ctx, s, FolderInput{Path: t.TempDir(), Kind: "movie", Label: "Films UHD"}, nil, domain.System)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(hd.Path, "Heat (1995)", "Heat.1995.1080p.BluRay.mkv"), "h")
	writeFile(t, filepath.Join(uhd.Path, "Heat (1995)", "Heat.1995.2160p.UHD.BluRay.mkv"), "u")
	svc := &Service{Store: s, Metadata: adoptTMDB, Now: func() time.Time { return now }}
	var id int64
	for _, lf := range []int64{hd.ID, uhd.ID} {
		res, _ := svc.Adopt(ctx, lf, []AdoptChoice{{Folder: "Heat (1995)", TMDB: "949"}}, domain.System)
		if res[0].Error != "" {
			t.Fatal(res[0].Error)
		}
		id = res[0].TitleID
	}
	if vs := versionsOf(t, s, id); len(vs) != 2 || vs[0].FourK || vs[0].Label != "Main" || !vs[1].FourK || vs[1].Label != "4K" {
		t.Errorf("%+v", vs)
	}
	// Found in 4K only.
	s = open(t)
	lf := addFolder(t, s)
	writeFile(t, filepath.Join(lf.Path, "Heat (1995)", "Heat.1995.2160p.UHD.BluRay.mkv"), "u")
	svc = &Service{Store: s, Metadata: adoptTMDB, Now: func() time.Time { return now }}
	res, _ := svc.Adopt(ctx, lf.ID, []AdoptChoice{{Folder: "Heat (1995)", TMDB: "949"}}, domain.System)
	if vs := versionsOf(t, s, res[0].TitleID); len(vs) != 1 || !vs[0].FourK || vs[0].Label != "4K" || !vs[0].IsMain {
		t.Errorf("4K only: %+v %+v", vs, res)
	}
}

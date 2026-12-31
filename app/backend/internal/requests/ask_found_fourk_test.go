package requests

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/library"
	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
)

// A movie found on disk only in 4K still takes a plain ask, which adds the
// plain copy beside it, and refuses a 4K one.
func TestAskPlainBesideFoundFourK(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	lf, err := database.Select[mediafiles.LibraryFolder](ctx, r.st.Read(), "library_folders", "kind = 'movie' ORDER BY id")
	if err != nil || len(lf) == 0 {
		t.Fatal(lf, err)
	}
	if err := os.MkdirAll(filepath.Join(lf[0].Path, "Dune (2024)"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(lf[0].Path, "Dune (2024)", "Dune.2024.2160p.mkv"), []byte("video"), 0o600); err != nil {
		t.Fatal(err)
	}
	id, err := library.AddMovie(ctx, r.st, movie("Dune: Part Two", 2024, "693134"), library.AddOptions{Adopt: &library.Adoption{FolderName: "Dune (2024)", File: "Dune (2024)/Dune.2024.2160p.mkv", Size: 5}}, nil, r.svc.Library.Clock(), domain.System)
	if err != nil {
		t.Fatal(err)
	}
	var in *InLibraryError
	if _, err := r.svc.Ask4K(ctx, r.bo, "693134"); !errors.As(err, &in) {
		t.Errorf("4K ask: %v", err)
	}
	a, err := r.svc.Ask(ctx, r.bo, "693134")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.svc.Approve(ctx, a.Ask.ID, r.luis, ApproveOptions{}); err != nil {
		t.Fatal(err)
	}
	vs, err := titleVersions(ctx, r.st.Read(), id)
	if err != nil || len(vs) != 2 || vs[0].Label != "4K" || !vs[0].FourK || vs[1].Label != plainCopyLabel || vs[1].FourK {
		t.Errorf("versions %+v %v", vs, err)
	}
}

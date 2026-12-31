package library

import (
	"context"
	"database/sql"
	"path"
	"slices"
	"strings"

	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/releasename"
	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
)

// name is the found file's name without its extension.
func (a Adoption) name() string { return strings.TrimSuffix(path.Base(a.File), path.Ext(a.File)) }

// release reads a found file by its own picture where it was read, else by
// its name.
func (a Adoption) release() releasename.Result {
	return releasename.Parse(mediafiles.JudgeName(a.name(), a.MediaInfo), releasename.Hints{Size: a.Size})
}

// MarkFourKCopies marks the copy of a title that holds 4K files as its 4K
// copy, for every title with 0. Requests tell a title's copies apart by that
// mark, so without it a movie found only in 4K counts as having its plain
// copy. A title with a 4K copy already and a request line's own copy are left
// as they are, and so are files, folders and Pick rules. It answers how many
// copies it marked.
func (s *Service) MarkFourKCopies(ctx context.Context, titleID int64, by domain.Actor) (int, error) {
	n := 0
	err := s.Store.Write(ctx, func(tx *sql.Tx) error {
		n = 0
		titles, err := mediafiles.CopiesByTitle(ctx, tx, titleID)
		if err != nil {
			return err
		}
		for _, vs := range titles {
			i := unmarkedFourK(vs)
			if i < 0 {
				continue
			}
			label := vs[i].Label
			if !vs[i].InFolderName() && !labelUsed(vs, mediafiles.FourKName) {
				label = mediafiles.FourKName
			}
			if err := mediafiles.MarkFourK(ctx, tx, vs[i].ID, label, ActorText(by)); err != nil {
				return err
			}
			n++
		}
		return nil
	})
	return n, err
}

// unmarkedFourK is the copy of vs to mark, -1 for none. With two 4K ones it
// is not the main copy, which stays the plain one.
func unmarkedFourK(vs []mediafiles.CopyFiles) int {
	if slices.ContainsFunc(vs, func(c mediafiles.CopyFiles) bool { return c.FourK }) {
		return -1
	}
	at := -1
	for i, c := range vs {
		if c.AskLine == "" && c.Holds4K() && (at < 0 || vs[at].IsMain) {
			at = i
		}
	}
	return at
}

func labelUsed(vs []mediafiles.CopyFiles, label string) bool {
	return slices.ContainsFunc(vs, func(c mediafiles.CopyFiles) bool { return strings.EqualFold(c.Label, label) })
}

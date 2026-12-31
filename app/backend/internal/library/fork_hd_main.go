package library

import (
	"context"
	"database/sql"

	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
)

// SortCopies is this fork's own rule: a movie's 4K copy is its 4K Version and
// its HD copy, once it holds a file, is Main. It marks the 4K copies found
// before imports did, then hands the main copy over. Files, folders and Pick
// rules stay. It answers how many it marked and handed over, and writes
// nothing when every title is in order.
func (s *Service) SortCopies(ctx context.Context) (marked, moved int, err error) {
	titles, err := mediafiles.CopiesByTitle(ctx, s.Store.Read(), 0)
	if err != nil {
		return 0, 0, err
	}
	for _, vs := range titles {
		if unmarkedFourK(vs) >= 0 {
			if marked, err = s.MarkFourKCopies(ctx, 0, domain.System); err != nil {
				return 0, 0, err
			}
			break
		}
	}
	if due, err := mediafiles.HDMains(ctx, s.Store.Read()); err != nil || len(due) == 0 {
		return marked, 0, err
	}
	err = s.Store.Write(ctx, func(tx *sql.Tx) error {
		due, err := mediafiles.HDMains(ctx, tx)
		if err != nil {
			return err
		}
		for title, version := range due {
			if err := mediafiles.MakeMain(ctx, tx, title, version, ActorText(domain.System)); err != nil {
				return err
			}
		}
		moved = len(due)
		return nil
	})
	return marked, moved, err
}

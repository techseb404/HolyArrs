package library

import (
	"context"
	"database/sql"
	"slices"
	"strings"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
)

// FourKRules answers the Pick rules a 4K copy of kind belongs on, given the
// ones it is on (0: none set up), and whether those are the plain copy's.
type FourKRules func(kind string, on int64) (to int64, plain bool)

// Sorted is how many copies SortCopies marked as 4K, put on the 4K Pick rules
// made main and named by
// their quality.
type Sorted struct{ Marked, Rules, Main, Named int }

// SortCopies is this fork's own rule: a movie's 4K copy is its 4K Version and
// its HD copy, once it holds a file, is the main one. It marks the 4K copies
// found before imports did, puts them on the 4K Pick rules, hands the main copy
// over, then names copies by their quality. Files and folders stay, and nothing is written when every title is in
// order.
func (s *Service) SortCopies(ctx context.Context, rules FourKRules) (n Sorted, err error) {
	titles, err := mediafiles.CopiesByTitle(ctx, s.Store.Read(), 0)
	if err != nil {
		return n, err
	}
	for _, vs := range titles {
		if unmarkedFourK(vs) >= 0 {
			if n.Marked, err = s.MarkFourKCopies(ctx, 0, domain.System); err != nil {
				return n, err
			}
			break
		}
	}
	if n.Rules, err = s.fourKOnItsRules(ctx, rules); err != nil {
		return n, err
	}
	due, err := mediafiles.HDMains(ctx, s.Store.Read())
	if err != nil {
		return n, err
	}
	names, err := mediafiles.CopyNames(ctx, s.Store.Read())
	if err != nil || len(due)+len(names) == 0 {
		return n, err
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
		names, err := mediafiles.CopyNames(ctx, tx)
		if err != nil {
			return err
		}
		for id, name := range names {
			if err := mediafiles.NameCopy(ctx, tx, id, name, ActorText(domain.System)); err != nil {
				return err
			}
		}
		n.Main, n.Named = len(due), len(names)
		return nil
	})
	return n, err
}

// fourKOnItsRules puts each 4K copy that is on Pick rules for a plain one, or
// on ones that take no 4K, on the 4K rules, and judges its files by them as an
// edit by hand does. Other rules were chosen for it, so they stay.
func (s *Service) fourKOnItsRules(ctx context.Context, rules FourKRules) (int, error) {
	db := s.Store.Read()
	vs, err := database.Select[mediafiles.Version](ctx, db, "versions", "four_k = 1 AND ask_line = '' ORDER BY id")
	if err != nil || rules == nil {
		return 0, err
	}
	sets, err := database.Select[mediafiles.PickRules](ctx, db, "pick_rules", "1=1")
	if err != nil {
		return 0, err
	}
	takes4K := map[int64]bool{}
	for _, p := range sets {
		takes4K[p.ID] = slices.ContainsFunc(p.Body.Steps, func(st mediafiles.Step) bool { return st.Allowed && strings.HasPrefix(st.Quality, "2160p") })
	}
	n := 0
	for _, v := range vs {
		var t mediafiles.Title
		if err := database.Get(ctx, db, "titles", v.TitleID, &t); err != nil || t.State == "removed" {
			continue
		}
		to, plain := rules(t.Kind, v.PickRulesID)
		if to == 0 || to == v.PickRulesID || (!plain && takes4K[v.PickRulesID]) {
			continue
		}
		if err := s.Store.Write(ctx, func(tx *sql.Tx) error {
			if err := PickRulesFor(tx, &to, t.Kind); err != nil {
				return err
			}
			if err := database.Get(ctx, tx, "versions", v.ID, &v); err != nil {
				return err
			}
			v.PickRulesID = to
			if err := database.Update(tx, "versions", &v, domain.System); err != nil {
				return err
			}
			_, err := goodEnoughTx(ctx, tx, v, t.KeepUpToDate, domain.System)
			return err
		}); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

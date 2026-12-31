package main

import (
	"context"
	"log"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/jobs"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/library"
	"github.com/HolyArrs/holyarrs/app/backend/internal/requests"
	"github.com/HolyArrs/holyarrs/app/backend/internal/shows"
)

// startLibraryChores runs the Library's start-up chores: picture repairs,
// quality reads of moved-over files, multi-episode links and the artist picture run.
func startLibraryChores(ctx context.Context, lib *library.Service, q *jobs.Queue) {
	// Once per install: grey stand-ins stored before they were refused are
	// removed, so the picture run below fetches the real ones.
	if n, err := lib.HealServerPlaceholders(ctx); err != nil || n > 0 {
		log.Printf("artwork: %d placeholder pictures removed, error %v", n, err)
	}
	sortCopies(ctx, lib)
	go func() { // a title just added or edited gets its name soon after
		for tick := time.NewTicker(time.Minute); ; {
			select {
			case <-ctx.Done():
				tick.Stop()
				return
			case <-tick.C:
				sortCopies(ctx, lib)
			}
		}
	}()
	go func() { // a share can take a while to answer
		if err := lib.MarkFolders(ctx); err != nil {
			log.Printf("library: marking the Library folders: %v", err)
		}
	}()
	// Once per install, in the background: files moved over from the old apps
	// get their quality read again, so good copies stop asking for a better one.
	go func() {
		if _, err := lib.RejudgeAdopted(ctx); err != nil {
			log.Printf("library: reading moved-over quality again: %v", err)
		}
		// Once per install (#1814): files are judged by the video codec the
		// inspection read, not the one their name gives.
		if _, err := lib.RejudgeInspectedCodec(ctx); err != nil {
			log.Printf("library: judging by inspected codec: %v", err)
		}
		if n, err := lib.RecheckAdoptedPoints(ctx); err != nil || n > 0 {
			log.Printf("library: rechecked adopted file points, %d slots changed, error %v", n, err)
		}
	}()
	// Once per install: a double file an older version adopted or imported for
	// one episode alone gets its other one, so it is not searched for again.
	go func() {
		if _, err := shows.New(lib).RelinkMultiEpisode(ctx); err != nil {
			log.Printf("library: linking multi-episode files: %v", err)
		}
	}()
	if err := lib.QueueRecheckWantedLanguage(ctx); err != nil {
		log.Printf("queue %s: %v", library.KindRecheckPickRules, err)
	}
	// Artists still without a picture get one soon after start, apart from
	// the slower MusicBrainz refresh.
	if _, _, err := q.Enqueue(ctx, library.KindArtistPictures, nil, map[string]any{"startup": true}, library.KindArtistPictures, domain.System); err != nil {
		log.Printf("queue %s: %v", library.KindArtistPictures, err)
	}
}

// sortCopies is this fork's own rule: copies are named 4K, HD or SD,
// a movie's HD copy is the main one, and its 4K one is on the 4K quality of the
// Request settings.
func sortCopies(ctx context.Context, lib *library.Service) {
	set, err := requests.ReadSettings(ctx, lib.Store.Read())
	if err != nil {
		log.Printf("library: sorting copies: %v", err)
		return
	}
	n, err := lib.SortCopies(ctx, fourKRulesOf(set))
	if err != nil || n != (library.Sorted{}) {
		log.Printf("library: %d copies marked 4K, %d put on the 4K quality, %d HD copies made main, %d copies named by quality, error %v", n.Marked, n.Rules, n.Main, n.Named, err)
	}
}

// fourKRulesOf tells anime by the anime quality its copy is on.
func fourKRulesOf(set requests.Settings) library.FourKRules {
	return func(kind string, on int64) (int64, bool) {
		plain, anime, to, animeTo := set.PickRulesID, set.AnimePickRulesID, set.FourKPickRulesID, set.AnimeFourKPickRulesID
		if kind == "show" {
			plain, anime, to, animeTo = set.ShowPickRulesID, set.ShowAnimePickRulesID, set.ShowFourKPickRulesID, set.ShowAnimeFourKPickRulesID
		}
		if on == anime && on != plain && animeTo != 0 {
			return animeTo, true
		}
		return to, on == plain || on == anime
	}
}

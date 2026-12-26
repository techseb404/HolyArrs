package sources

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/jobs"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/webserver"
	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
	"github.com/HolyArrs/holyarrs/app/backend/internal/metadata"
)

// startAudio answers POST /api/v1/releases/audio: which audio languages the
// Sources have a movie in. The movie is read from its TMDB id alone, so the
// caller never chooses the words the Sources are asked.
func (h *Handlers) startAudio(w http.ResponseWriter, r *http.Request) {
	var in struct {
		TMDb int64 `json:"tmdb"`
	}
	if !webserver.Decode(w, r, &in, `body is {"tmdb": int}`) {
		return
	}
	m, ok := h.audioMovie(w, r, in.TMDb)
	if !ok {
		return
	}
	lang := metadata.TextLanguage(r)
	key := audioKey(in.TMDb, lang)
	if a := h.audioNow(r, key); a.State == "running" || a.State == "done" {
		webserver.WriteJSON(w, http.StatusOK, a)
		return
	}
	if ok, err := handSearchable(r, h.Store); err != nil {
		webserver.Internal(w, "sources", err)
		return
	} else if !ok {
		webserver.Fail(w, http.StatusConflict, "No Indexer to search. Add one or turn one on in Settings › Indexers.")
		return
	}
	rules, err := mediafiles.DefaultRulesID(r.Context(), h.Store.Read(), "movie")
	if err != nil {
		webserver.Internal(w, "sources", err)
		return
	}
	if who, signed := webserver.From(r.Context()); signed && !who.Has(webserver.PermManageLibrary) && !h.audio.mayStart(who.UserID, time.Now()) {
		webserver.Fail(w, http.StatusTooManyRequests, "That is a lot of checks. Try again in an hour.")
		return
	}
	base, _, _ := strings.Cut(lang, "-")
	params := map[string]any{"by_hand": true, "tmdb": in.TMDb, "imdb": m.IDs["imdb"], "name": m.Name, "original_language": m.OriginalLanguage,
		"year": m.Year, "pick_rules_id": rules, "name_languages": []string{lang, base}}
	id, _, err := h.Queue.Enqueue(r.Context(), jobs.KindReleaseCheck, nil, params, "audio_check:"+key, actorOf(r))
	if err != nil {
		webserver.Internal(w, "sources", err)
		return
	}
	h.audio.setJob(key, id)
	webserver.WriteJSON(w, http.StatusAccepted, audioAnswer{State: "running", Languages: []audioCount{}})
}

// getAudio answers GET /api/v1/releases/audio/{tmdb}: the check's answer,
// "running" while it runs, "none" when the movie was not checked lately.
func (h *Handlers) getAudio(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("tmdb"), 10, 64)
	if err != nil {
		id = 0
	}
	if _, ok := h.audioMovie(w, r, id); !ok {
		return
	}
	webserver.WriteJSON(w, http.StatusOK, h.audioNow(r, audioKey(id, metadata.TextLanguage(r))))
}

// audioKey names a check: the language chooses the names asked, so each
// has its own answer.
func audioKey(tmdb int64, lang string) string { return strconv.FormatInt(tmdb, 10) + ":" + lang }

// audioMovie reads the movie, and refuses one above the person's age limit.
func (h *Handlers) audioMovie(w http.ResponseWriter, r *http.Request, tmdb int64) (metadata.Movie, bool) {
	if tmdb <= 0 {
		webserver.Fail(w, http.StatusBadRequest, "the movie's TMDB id is needed")
		return metadata.Movie{}, false
	}
	m, err := h.Metadata.Movie(r.Context(), "tmdb:"+strconv.FormatInt(tmdb, 10))
	switch {
	case errors.Is(err, metadata.ErrNotFound):
		webserver.Fail(w, http.StatusNotFound, "not found")
		return metadata.Movie{}, false
	case err != nil || m.Name == "":
		webserver.Fail(w, http.StatusBadGateway, "The movie could not be looked up. Try again in a moment.")
		return metadata.Movie{}, false
	}
	if h.MovieAllowed != nil && !h.MovieAllowed(r, m) {
		webserver.Fail(w, http.StatusForbidden, metadata.AboveLimit)
		return metadata.Movie{}, false
	}
	return m, true
}

// audioNow is where a check stands. A finished Job's releases are counted
// once and only the counts are kept.
func (h *Handlers) audioNow(r *http.Request, key string) audioAnswer {
	if a, ok := h.audio.kept(key, time.Now()); ok {
		return a
	}
	none := audioAnswer{State: "none", Languages: []audioCount{}}
	id := h.audio.job(key)
	if id == 0 {
		return none
	}
	var j domain.Job
	if err := database.Get(r.Context(), h.Store.Read(), "jobs", id, &j); err != nil {
		return none
	}
	if j.State == "queued" || j.State == "running" {
		none.State = "running"
		return none
	}
	views, ok := h.search().CheckResult(id)
	if !ok && j.State == "done" {
		return none // finished too long ago: check again
	}
	if note, unanswered := j.Result["note"].(string); j.State != "done" || unanswered {
		none.State = "failed"
		if who, signed := webserver.From(r.Context()); !signed || who.Has(webserver.PermManageLibrary) {
			none.Reason = note
			if j.Error != nil {
				none.Reason = j.Error.Message
			}
		}
		return none
	}
	a := countAudio(views, time.Now().UTC())
	h.audio.keep(key, a)
	return a
}

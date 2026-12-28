package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/alerts"
	"github.com/HolyArrs/holyarrs/app/backend/internal/metadata"
	"github.com/HolyArrs/holyarrs/app/backend/internal/plugins"
	"github.com/HolyArrs/holyarrs/app/frontend"
)

// alertWordsKept is how long a language's lines are kept before its pack is
// read again, so a new or updated pack is used without a restart.
const alertWordsKept = 10 * time.Minute

// alertWords reads the lines Alerts send out of the installed language packs.
type alertWords struct {
	// packs is set once the packs are ready; until then every line is English.
	packs atomic.Pointer[plugins.Languages]

	mu   sync.Mutex
	lang string
	at   time.Time
	said *alerts.Phrases
}

func (w *alertWords) lines(lang string) *alerts.Phrases {
	packs := w.packs.Load()
	if packs == nil {
		return nil
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.lang == lang && time.Since(w.at) < alertWordsKept {
		return w.said
	}
	raw, _, err := packs.Pack(lang)
	if err != nil {
		if !errors.Is(err, plugins.ErrNotInstalled) {
			log.Printf("alerts: reading the %s language pack: %v", lang, err)
		}
		w.said = nil
	} else {
		w.said = packPhrases(raw)
	}
	w.lang, w.at = lang, time.Now()
	return w.said
}

// pageLines are the parts of the server's lines only a page shows: row
// titles, card strips and the import preview. Many are short and general, so
// they could be taken for a line of an Alert.
var pageLines = []string{"server.discover.", "server.suggest.", "server.titles.", "server.music.", "server.musictitles.", "server.migrate."}

// packPhrases pairs a pack's lines with the English ones. A pack without its
// keys only fits the exact build it was made for, which Go cannot check, so it
// gives nothing.
func packPhrases(raw []byte) *alerts.Phrases {
	var en map[string]string
	var pack struct {
		Keys   []string  `json:"keys"`
		Values []*string `json:"values"`
	}
	if json.Unmarshal(frontend.ServerLines, &en) != nil || json.Unmarshal(raw, &pack) != nil || len(pack.Keys) != len(pack.Values) {
		return nil
	}
	said := map[string]string{}
	for i, key := range pack.Keys {
		if line := en[key]; line != "" && pack.Values[i] != nil && !hasAnyPrefix(key, pageLines) {
			said[line] = *pack.Values[i]
		}
	}
	return alerts.NewPhrases(said)
}

func hasAnyPrefix(s string, prefixes []string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}

// alertTitleText names a title in an app language from the texts kept with its
// details; nothing is asked outside.
func alertTitleText(md metadata.Provider) func(context.Context, string, string, string) (string, string) {
	return func(ctx context.Context, kind, tmdb, lang string) (string, string) {
		x, ok := metadata.TexterFor(ctx, md)
		if !ok {
			return "", ""
		}
		text, _ := x.KeptText(ctx, kind, tmdb, lang)
		return text.Name, text.Overview
	}
}

// alertEpisodeNames names a season's episodes in an app language.
func alertEpisodeNames(md metadata.Provider) func(context.Context, string, int, string) map[int]string {
	return func(ctx context.Context, tmdb string, season int, lang string) map[int]string {
		x, ok := metadata.SeasonTexterFor(ctx, md)
		if !ok {
			return nil
		}
		texts, err := x.SeasonText(ctx, tmdb, season, lang)
		if err != nil {
			return nil
		}
		names := map[int]string{}
		for n, text := range texts {
			names[n] = text.Name
		}
		return names
	}
}

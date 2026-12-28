package alerts

import (
	"context"
	"path"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// episodeNamesWait caps the episode name lookup, so a slow metadata server
// never holds a message up for long.
const episodeNamesWait = 10 * time.Second

// translator says one message's English lines in an app language.
type translator struct {
	lang  string
	books []*Phrases
	// name is the title as the Library record writes it and shown how the
	// language names it.
	name, shown string
}

// gapsTyped are the gaps that hold a name, a file, a number or something a
// person typed, shown as they are. Any other gap can hold a line of HolyArrs'
// own (a reason), read like one.
var gapsTyped = map[string]bool{"release": true, "downloader": true, "person": true, "note": true, "file": true, "path": true, "site": true,
	"from": true, "to": true, "was": true, "now": true, "version": true, "n": true, "id": true, "which": true, "score": true}

// gapsOfTitle are the gaps that may start with the title's name.
var gapsOfTitle = map[string]bool{"name": true, "label": true, "title": true, "a": true, "it": true, "what": true}

// text says a whole text at once (a person's note can hold line breaks), or
// each of its lines when that is not one known line.
func (t translator) text(s string) string {
	if out, ok := t.line(s, 0); ok {
		return out
	}
	return t.lines(s)
}

// lines says each line of s on its own.
func (t translator) lines(s string) string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		if out, ok := t.line(l, 0); ok {
			lines[i] = out
		}
	}
	return strings.Join(lines, "\n")
}

func (t translator) line(s string, depth int) (string, bool) {
	// A health check with no subject leaves a space at the end.
	s = strings.TrimRight(s, " ")
	if s == "" || depth > 2 {
		return s, false
	}
	if out, ok := t.known(s, depth); ok {
		return out, true
	}
	if bare, ok := strings.CutSuffix(s, "."); ok {
		if out, ok := t.known(bare, depth); ok {
			return strings.TrimSuffix(out, ".") + ".", true
		}
	}
	// A note at the end is what a person typed.
	if head, note, ok := strings.Cut(s, " Note: "); ok && depth == 0 {
		if out, ok := t.known(head, depth); ok {
			return out + " Note" + t.colon() + note, true
		}
	}
	// Several reasons in one line, said only when each is known.
	if parts := strings.Split(s, "; "); len(parts) > 1 {
		for i, p := range parts {
			out, ok := t.known(p, depth+1)
			if !ok {
				return s, false
			}
			parts[i] = out
		}
		return strings.Join(parts, "; "), true
	}
	return s, false
}

func (t translator) known(s string, depth int) (string, bool) {
	for _, b := range t.books {
		if b == nil {
			continue
		}
		if out, ok := b.exact[s]; ok {
			return out, true
		}
		for _, ph := range b.lines {
			if vals, ok := ph.read(s); ok {
				return t.fill(ph, vals, depth), true
			}
		}
	}
	return s, false
}

func (t translator) fill(ph phrase, vals map[string]string, depth int) string {
	for gap, v := range vals {
		switch {
		case fileSize.MatchString(v):
			vals[gap] = t.size(v)
		case gapsOfTitle[gap]:
			vals[gap] = t.label(v)
		case gap == "time":
			vals[gap] = shownTime(v)
		case !gapsTyped[gap]:
			vals[gap], _ = t.line(v, depth+1)
		}
	}
	return ph.fill(vals)
}

// own fills one of the language's own lines with values that are known, for a
// line that cannot be read back for sure ("The Road to X" in "Renamed to").
func (t translator) own(en string, pairs ...string) (string, bool) {
	b := ownPhrases[t.lang]
	if b == nil {
		return "", false
	}
	want := cutPhrase(en, "")
	for _, ph := range b.lines {
		if strings.Join(ph.parts, "{}") != strings.Join(want.parts, "{}") {
			continue
		}
		vals := map[string]string{}
		for i := 0; i+1 < len(pairs); i += 2 {
			vals[pairs[i]] = pairs[i+1]
		}
		return ph.fill(vals), true
	}
	return "", false
}

// label is a title with its year, seasons or albums after it, the title named
// as the language does.
func (t translator) label(s string) string {
	if t.name == "" {
		return s
	}
	tail, ok := strings.CutPrefix(s, t.name)
	if !ok {
		return s
	}
	if r, _ := utf8.DecodeRuneInString(tail); tail != "" && (unicode.IsLetter(r) || unicode.IsNumber(r)) {
		return s // another, longer name
	}
	for _, w := range labelWords[t.lang] {
		tail = w.en.ReplaceAllString(tail, w.said)
	}
	return t.shown + tail
}

type labelWord struct {
	en   *regexp.Regexp
	said string
}

// labelWords are the words a request or report puts after a title's name.
var labelWords = map[string][]labelWord{"fr-ca": {
	{regexp.MustCompile(`^( \(\d{4}\))? in ([^,]+)`), "$1 en $2"},
	{regexp.MustCompile(`\bfuture seasons only\b`), "prochaines saisons seulement"},
	{regexp.MustCompile(`\bthe whole show\b`), "toute la série"},
	{regexp.MustCompile(`\bevery album\b`), "tous les albums"},
	{regexp.MustCompile(` and (\d+) more albums\b`), " et $1 autres albums"},
	{regexp.MustCompile(`\bepisode (\d+) of season (\d+)`), "épisode $1 de la saison $2"},
	{regexp.MustCompile(`\b(\d+) episodes of season (\d+)`), "$1 épisodes de la saison $2"},
	{regexp.MustCompile(`\b[Ss]eason (\d)`), "saison $1"},
	{regexp.MustCompile(`\bseasons (\d)`), "saisons $1"},
	{regexp.MustCompile(`\b[Tt]rack (\d)`), "piste $1"},
	{regexp.MustCompile(`(\d) and (\d|épisode)`), "$1 et $2"},
}}

// french says the language puts a space before a colon.
func (t translator) french() bool { return t.lang == "fr" || t.lang == "fr-ca" }

func (t translator) colon() string {
	if t.french() {
		return " : "
	}
	return ": "
}

var fileSize = regexp.MustCompile(`^\d+(\.\d+)? (KB|MB|GB|TB)$`)

// size writes "1.5 GB" with the language's comma and unit.
func (t translator) size(s string) string {
	if !t.french() {
		return s
	}
	return strings.NewReplacer(".", ",", "B", "o", "K", "k").Replace(s)
}

// shownTime is an RFC 3339 stamp as a date and time on the server's clock,
// without the parts a person does not read.
func shownTime(s string) string {
	at, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return s
	}
	return at.Local().Format("2006-01-02 15:04")
}

// lang is the owner's app language, "" when none was picked.
func (s *Sender) lang(ctx context.Context) string {
	if s.Lang == nil {
		return ""
	}
	return s.Lang(ctx)
}

// inLanguage is m in the owner's app language: its lines, the title's name and
// description and the episodes' names. What has no words in that language stays
// English. The message a webhook or plugin gets is never changed: programs
// read it.
func (s *Sender) inLanguage(ctx context.Context, m Message) Message {
	lang := strings.ToLower(s.lang(ctx))
	// A summary holds only names, and a plugin's words are its own.
	if lang == "" || lang == "en" || m.Moment == MomentSummary || m.Moment == MomentPlugin {
		return m
	}
	t := translator{lang: lang, books: []*Phrases{ownPhrases[lang]}, name: m.TitleName}
	if s.Lines != nil {
		t.books = append(t.books, s.Lines(lang))
	}
	kind, tmdb := m.TitleKind, m.TitleTMDB
	switch {
	case m.Movie != nil:
		kind, tmdb, t.name = "movie", m.Movie.TMDB, m.Movie.Name
	case m.Show != nil:
		kind, tmdb, t.name = "show", m.Show.TMDB, m.Show.Name
		if tmdb == m.Show.TVDB || tmdb == m.Show.TVMaze {
			tmdb = "" // see titleRef
		}
	}
	t.shown = t.name
	if s.TitleText != nil && tmdb != "" && !m.ownName {
		name, about := s.TitleText(ctx, kind, tmdb, lang)
		if name != "" {
			t.shown = name
		}
		if about != "" && m.About != "" {
			m.About = about
		}
	}
	m.Text = s.episodesIn(ctx, m, lang)
	if m.Event != nil {
		return t.event(m)
	}
	m.Subject, _ = t.line(m.Subject, 0)
	m.Text = t.text(m.Text)
	return m
}

// event says a Library moment. Its subject already starts with the moment's
// word in the language.
func (t translator) event(m Message) Message {
	head := m.headWord()
	if rest, ok := strings.CutPrefix(m.Subject, head+": "); ok {
		m.Subject = head + t.colon() + t.label(rest)
	}
	first, rest, more := strings.Cut(m.Text, "\n")
	said := ""
	str := func(k string) string { v, _ := m.Event.Data[k].(string); return v }
	switch m.Moment {
	case MomentRename:
		if from, to := str("from"), str("to"); from != "" && to != "" {
			said, _ = t.own("Renamed {from} to {to}", "from", path.Base(from), "to", path.Base(to))
		}
	case MomentGrab:
		if r, d := str("release"), str("downloader"); first == "Sent "+r+" to "+d {
			said, _ = t.own("Sent {release} to {downloader}", "release", r, "downloader", d)
		}
	}
	if said == "" {
		m.Text = t.lines(m.Text)
		return m
	}
	m.Text = said
	if more {
		m.Text += "\n" + t.lines(rest)
	}
	return m
}

// bareEpisode is a name that only says the number ("Épisode 4"), which says
// less than the name the Library has.
var bareEpisode = regexp.MustCompile(`^\p{L}+ \d+$`)

// episodesIn is m's text with its episodes named in lang. A show numbered by
// another source keeps its names: the same number can be another episode.
func (s *Sender) episodesIn(ctx context.Context, m Message, lang string) string {
	if s.EpisodeNames == nil || !m.tmdbNumbers || m.Show == nil || m.Show.TMDB == "" || len(m.Episodes) == 0 {
		return m.Text
	}
	ctx, cancel := context.WithTimeout(ctx, episodeNamesWait)
	defer cancel()
	seasons := map[int]map[int]string{}
	text := m.Text
	for _, e := range m.Episodes {
		if e.Name == "" {
			continue
		}
		names, ok := seasons[e.Season]
		if !ok {
			names = s.EpisodeNames(ctx, m.Show.TMDB, e.Season, lang)
			seasons[e.Season] = names
		}
		if n := names[e.Number]; n != "" && !bareEpisode.MatchString(n) {
			text = strings.ReplaceAll(text, e.Label()+" "+e.Name, e.Label()+" "+n)
		}
	}
	return text
}

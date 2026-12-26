package sources

import (
	"cmp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/releasename"
)

// An audio check tells a person which audio languages the Sources have a
// movie in before they ask for it. It runs a release check and keeps only
// counts: no release name, Source or link reaches someone who may only ask.

// audioKeep is how long an answer is shown before the Sources may be asked
// again; audioMax is how many are kept.
const (
	audioKeep = 6 * time.Hour
	audioMax  = 500
)

// audioPerHour is how many checks someone who does not manage the Library
// may start in an hour, so browsing never uses up the Sources' limits.
const audioPerHour = 20

// audioCount is how many copies name one audio language. Regions counts the
// ones whose name also says which dub ("fr-CA" for VFQ, "es-419" for
// LATINO); a copy with two dubs counts in both.
type audioCount struct {
	Language string         `json:"language"`
	Count    int            `json:"count"`
	Regions  map[string]int `json:"regions,omitempty"`
}

// audioAnswer is what a check found. Several are copies that say they have
// more than one language without naming one; Unnamed name none at all.
type audioAnswer struct {
	State     string       `json:"state"` // none, running, done or failed
	At        *time.Time   `json:"at,omitempty"`
	Total     int          `json:"total"`
	Languages []audioCount `json:"languages"`
	Several   int          `json:"several"`
	Unnamed   int          `json:"unnamed"`
	// Reason says why a check failed. It can name Sources, so only people who
	// manage the Library get it.
	Reason string `json:"reason,omitempty"`
}

// audioDubs are the regions of a dub a release name tags, by language.
func audioDubs(name string) (language string, regions []string) {
	switch releasename.FrenchVersion(name) {
	case releasename.FrenchFrance:
		return "fr", []string{"fr-FR"}
	case releasename.FrenchQuebec:
		return "fr", []string{"fr-CA"}
	case releasename.FrenchBoth:
		return "fr", []string{"fr-FR", "fr-CA"}
	case releasename.FrenchInternational:
		return "fr", nil
	}
	switch releasename.SpanishVersion(name) {
	case releasename.SpanishSpain:
		return "es", []string{"es-ES"}
	case releasename.SpanishLatin:
		return "es", []string{"es-419"}
	case releasename.SpanishBoth:
		return "es", []string{"es-ES", "es-419"}
	}
	return "", nil
}

// anotherTitle says the release was judged to be for another movie.
func anotherTitle(v ReleaseView) bool {
	return slices.ContainsFunc(v.Reasons, func(r Reason) bool { return r.Effect == "fail" && strings.HasPrefix(r.Code, "match.") })
}

// countAudio counts the audio languages of the movie's copies, most common
// first. Copies the Quality Rules refuse count too: what matters here is
// whether the language exists.
func countAudio(views []ReleaseView, at time.Time) audioAnswer {
	out := audioAnswer{State: "done", At: &at, Languages: []audioCount{}}
	for _, v := range views {
		if anotherTitle(v) {
			continue
		}
		out.Total++
		var langs []string
		if v.Read != nil {
			langs = slices.Clone(v.Read.Languages)
		}
		dubbed, regions := audioDubs(v.Name)
		if dubbed != "" && !slices.Contains(langs, dubbed) {
			langs = append(langs, dubbed)
		}
		if len(langs) == 0 {
			p := releasename.Parse(v.Name, releasename.Hints{})
			if p.Has("multi") {
				out.Several++
			} else {
				out.Unnamed++
			}
			continue
		}
		slices.Sort(langs)
		for _, l := range slices.Compact(langs) {
			i := slices.IndexFunc(out.Languages, func(c audioCount) bool { return c.Language == l })
			if i < 0 {
				i = len(out.Languages)
				out.Languages = append(out.Languages, audioCount{Language: l})
			}
			c := &out.Languages[i]
			c.Count++
			if l != dubbed {
				continue
			}
			for _, r := range regions {
				if c.Regions == nil {
					c.Regions = map[string]int{}
				}
				c.Regions[r]++
			}
		}
	}
	slices.SortStableFunc(out.Languages, func(a, b audioCount) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), strings.Compare(a.Language, b.Language))
	})
	return out
}

// audioChecks keeps the answers by movie and language asked in, the Jobs
// still running, and who started how many. The zero value is ready.
type audioChecks struct {
	mu      sync.Mutex
	answers map[string]audioAnswer
	jobs    map[string]int64
	started map[int64][]time.Time
}

func (c *audioChecks) kept(key string, now time.Time) (audioAnswer, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	a, ok := c.answers[key]
	return a, ok && now.Sub(*a.At) < audioKeep
}

func (c *audioChecks) keep(key string, a audioAnswer) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.answers == nil {
		c.answers = map[string]audioAnswer{}
	}
	delete(c.jobs, key)
	for len(c.answers) >= audioMax {
		oldest := ""
		for k, v := range c.answers {
			if oldest == "" || v.At.Before(*c.answers[oldest].At) {
				oldest = k
			}
		}
		delete(c.answers, oldest)
	}
	c.answers[key] = a
}

func (c *audioChecks) job(key string) int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.jobs[key]
}

func (c *audioChecks) setJob(key string, id int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.jobs == nil {
		c.jobs = map[string]int64{}
	}
	c.jobs[key] = id
}

// mayStart counts one more check for a person, false when they started
// audioPerHour of them within the hour.
func (c *audioChecks) mayStart(user int64, now time.Time) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.started == nil {
		c.started = map[int64][]time.Time{}
	}
	recent := slices.DeleteFunc(c.started[user], func(t time.Time) bool { return now.Sub(t) >= time.Hour })
	if len(recent) >= audioPerHour {
		c.started[user] = recent
		return false
	}
	c.started[user] = append(recent, now)
	return true
}

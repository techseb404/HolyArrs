package metadata

import (
	"context"
	"encoding/json"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// TitleVideoer reads one title's trailers in a reader's language.
type TitleVideoer interface {
	TitleVideos(ctx context.Context, kind, tmdbID, lang string) ([]DetailVideo, error)
}

// TitleVideoerFor returns the title trailer surface selected for ctx.
func TitleVideoerFor(ctx context.Context, provider Provider) (TitleVideoer, bool) {
	if sw, ok := provider.(*Switch); ok {
		provider = sw.pick(ctx)
	}
	v, ok := provider.(TitleVideoer)
	return v, ok
}

// tmdbVideo is a video as TMDB lists it.
type tmdbVideo struct {
	Key      string  `json:"key"`
	Name     string  `json:"name"`
	Site     string  `json:"site"`
	Type     string  `json:"type"`
	Official bool    `json:"official"`
	Language *string `json:"iso_639_1"`
	Country  *string `json:"iso_3166_1"`
}

// subtitledTrailer matches a trailer name saying its audio is the original.
var subtitledTrailer = regexp.MustCompile(`(?i)\b(vost\w*|vo|omu|ov|sub(s|bed|titled)?)\b|sous-titr|subtitul|untertitel|sottotitol|legendad`)

// videosFor reads the videos of the title at path for the languages in q,
// and the title's original language.
func (t *TMDB) videosFor(ctx context.Context, path string, q url.Values) ([]tmdbVideo, string, error) {
	q.Set("append_to_response", "videos")
	b, err := t.get(ctx, path, q)
	if err != nil {
		return nil, "", err
	}
	var raw struct {
		OriginalLanguage string `json:"original_language"`
		Videos           struct {
			Results []tmdbVideo `json:"results"`
		} `json:"videos"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil, "", err
	}
	return raw.Videos.Results, raw.OriginalLanguage, nil
}

// TitleVideos reads a title's videos in the reader's language:
// Details lists only the English ones, since TMDB gives one language when none
// is named. Trailers come before teasers, then those that speak the language
// before subtitled ones, then the reader's region (Canadian French before
// France's), then official ones.
func (t *TMDB) TitleVideos(ctx context.Context, kind, tmdbID, lang string) ([]DetailVideo, error) {
	n, err := strconv.ParseInt(tmdbID, 10, 64)
	if err != nil || n <= 0 || (kind != "movie" && kind != "show") {
		return nil, ErrNotFound
	}
	lang = strings.ToLower(lang)
	// The app's code, not TMDB's (nb, not no), so pages can compare it.
	code, _, _ := strings.Cut(lang, "-")
	path := "/" + tvPath(kind) + "/" + strconv.FormatInt(n, 10)
	found, original, err := t.videosFor(ctx, path, url.Values{"language": {TMDBLanguage(lang)}, "include_video_language": {TMDBCode(lang)}})
	if err != nil {
		return nil, err
	}
	if lang != code {
		// A plain "fr" brings France's videos alone, so the region's own are
		// a second read. TMDB also takes "fr-CA,fr" in one, but the metadata
		// server answered no video at all to that. Without the second read
		// the language's others are still listed.
		if own, _, err := t.videosFor(ctx, path, url.Values{"language": {TMDBLanguage(lang)}}); err == nil {
			found = append(own, found...)
		}
	}
	type ranked struct {
		v    DetailVideo
		rank int
	}
	var list []ranked
	for _, v := range found {
		score := LangScore(lang, v.Language, v.Country)
		if score == 0 || v.Site != "YouTube" || (v.Type != "Trailer" && v.Type != "Teaser") || !youTubeKey.MatchString(v.Key) {
			continue
		}
		rank := 2 * score
		if v.Type == "Trailer" {
			rank += 20
		}
		// TMDB files a subtitled trailer under its subtitles' language. "VO" on
		// a title made in the reader's language does speak it.
		subtitled := original != TMDBCode(lang) && subtitledTrailer.MatchString(v.Name)
		if !subtitled {
			rank += 10
		}
		if v.Official {
			rank++
		}
		out := DetailVideo{Key: v.Key, Name: v.Name, Type: v.Type, Official: v.Official, Language: code, Subtitled: subtitled}
		if v.Country != nil {
			out.Country = strings.ToUpper(*v.Country)
		}
		if slices.ContainsFunc(list, func(r ranked) bool { return r.v.Key == v.Key }) {
			continue
		}
		list = append(list, ranked{out, rank})
	}
	slices.SortStableFunc(list, func(a, b ranked) int { return b.rank - a.rank })
	out := make([]DetailVideo, 0, len(list))
	for _, r := range list {
		out = append(out, r.v)
	}
	return out, nil
}

// ReaderVideos is a title's videos as a page in lang lists them: the reader's
// own first, then videos. An English page, or a source with no such list,
// has videos alone.
func ReaderVideos(ctx context.Context, provider Provider, kind, id, lang string, videos []DetailVideo) ([]DetailVideo, error) {
	src, ok := TitleVideoerFor(ctx, provider)
	if !ok || TMDBCode(lang) == "en" {
		return videos, nil
	}
	own, err := src.TitleVideos(ctx, kind, id, lang)
	if err != nil || len(own) == 0 {
		return videos, err
	}
	return WithReaderVideos(own, videos), nil
}

// PageTrailer is the trailer a page in lang puts first: the reader's own
// (the list has their region first), else PickTrailer's. The page itself
// chooses the same way (pageTrailer in trailer.ts).
func PageTrailer(videos []DetailVideo, lang string) (DetailVideo, bool) {
	code, _, _ := strings.Cut(strings.ToLower(lang), "-")
	if code != "en" {
		for _, v := range videos {
			if v.Type == "Trailer" && v.Language == code && youTubeKey.MatchString(v.Key) {
				return v, true
			}
		}
	}
	return PickTrailer(videos, code)
}

// WithReaderVideos is videos with the reader's own first, each once and no
// more than a page shows.
func WithReaderVideos(own, videos []DetailVideo) []DetailVideo {
	out := make([]DetailVideo, 0, maxVideos)
	for _, v := range slices.Concat(own, videos) {
		if len(out) < maxVideos && !slices.ContainsFunc(out, func(o DetailVideo) bool { return o.Key == v.Key }) {
			out = append(out, v)
		}
	}
	return out
}

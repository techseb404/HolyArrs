package metadata

import (
	"context"
	"encoding/json"
	"net/url"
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

// TitleVideos reads a title's videos in the reader's language:
// Details lists only the English ones, since TMDB gives one language when none
// is named. Trailers come before teasers, then the reader's region (Canadian
// French before France's), then official ones.
func (t *TMDB) TitleVideos(ctx context.Context, kind, tmdbID, lang string) ([]DetailVideo, error) {
	n, err := strconv.ParseInt(tmdbID, 10, 64)
	if err != nil || n <= 0 || (kind != "movie" && kind != "show") {
		return nil, ErrNotFound
	}
	lang = strings.ToLower(lang)
	b, err := t.get(ctx, "/"+tvPath(kind)+"/"+strconv.FormatInt(n, 10),
		url.Values{"append_to_response": {"videos"}, "language": {TMDBLanguage(lang)}, "include_video_language": {TMDBCode(lang)}})
	if err != nil {
		return nil, err
	}
	var raw struct {
		Videos struct {
			Results []struct {
				Key      string  `json:"key"`
				Name     string  `json:"name"`
				Site     string  `json:"site"`
				Type     string  `json:"type"`
				Official bool    `json:"official"`
				Language *string `json:"iso_639_1"`
				Country  *string `json:"iso_3166_1"`
			} `json:"results"`
		} `json:"videos"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil, err
	}
	type ranked struct {
		v    DetailVideo
		rank int
	}
	var list []ranked
	for _, v := range raw.Videos.Results {
		score := LangScore(lang, v.Language, v.Country)
		if score == 0 || v.Site != "YouTube" || (v.Type != "Trailer" && v.Type != "Teaser") || !youTubeKey.MatchString(v.Key) {
			continue
		}
		rank := 2 * score
		if v.Type == "Trailer" {
			rank += 10
		}
		if v.Official {
			rank++
		}
		out := DetailVideo{Key: v.Key, Name: v.Name, Type: v.Type, Official: v.Official, Language: *v.Language}
		if v.Country != nil {
			out.Country = strings.ToUpper(*v.Country)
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

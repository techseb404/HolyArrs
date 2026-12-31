package requests

import (
	"cmp"
	"net/http"

	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
	"github.com/HolyArrs/holyarrs/app/backend/internal/metadata"
)

// addNames gives the movies and shows asked for their names in the asking
// page's language, from their kept texts (no outside call). An ask stores the
// English name it was made with, which stays where no text is kept. A title
// the user renamed in the Library is left as it is.
func (h *AskHandlers) addNames(r *http.Request, vs []View) {
	lang := metadata.TextLanguage(r)
	if lang == "en" || h.Svc.Metadata == nil {
		return
	}
	var ids []int64
	for _, v := range vs {
		if v.TitleID != nil && v.Kind != "artist" {
			ids = append(ids, *v.TitleID)
		}
	}
	inLibrary, err := mediafiles.TextRefs(r.Context(), h.Svc.Store.Read(), ids)
	if err != nil {
		return // the names asked with are still right
	}
	at := map[int][2]string{}
	refs := make([][2]string, 0, len(vs))
	for i, v := range vs {
		ref := [2]string{v.Kind, v.TMDBID}
		if v.TitleID != nil {
			ref = inLibrary[*v.TitleID]
		}
		if v.Kind == "artist" || ref[1] == "" {
			continue
		}
		at[i], refs = ref, append(refs, ref)
	}
	names := metadata.KeptNames(r.Context(), h.Svc.Metadata, refs, lang)
	for i, ref := range at {
		vs[i].Name = cmp.Or(names[ref], vs[i].Name)
	}
}

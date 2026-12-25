package library

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
)

// filesAtPath finds the present movie and show files a path from another app names.
// That app may see the same disk under another root (D:/Media/Movies against
// /data/movies), so the end of the path is matched against the stored relative
// paths and the longest match wins. Two Library folders can hold the same
// relative path, so more than one file can come back.
func (s *Service) filesAtPath(ctx context.Context, name string) ([]int64, error) {
	parts := strings.FieldsFunc(name, func(r rune) bool { return r == '/' || r == '\\' })
	ends := make([]string, 0, len(parts))
	for i := range parts {
		ends = append(ends, strings.Join(parts[i:], "/"))
	}
	raw, err := json.Marshal(ends)
	if err != nil {
		return nil, err
	}
	// The second state test is the one files_active_path is built on, so the
	// lookup reads that index.
	files, err := database.Select[mediafiles.File](ctx, s.Store.Read(), "files",
		`state = 'present' AND state IN ('present','missing') AND role = 'main'
		AND lower(relative_path) IN (SELECT lower(value) FROM json_each(?))
		ORDER BY length(relative_path) DESC, id LIMIT ?`, string(raw), maxCheckFiles)
	if err != nil {
		return nil, err
	}
	ids := []int64{}
	for _, f := range files {
		if len(f.RelativePath) == len(files[0].RelativePath) {
			ids = append(ids, f.ID)
		}
	}
	return ids, nil
}

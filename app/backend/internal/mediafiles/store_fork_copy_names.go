package mediafiles

import (
	"context"
	"database/sql"
	"slices"
	"strings"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
)

// Fork only. A copy is named by its quality: 4K, HD (720p and 1080p) or SD.

// autoNames are the names HolyArrs gives a copy itself. Any other one was
// typed by a person, or is a request line's, and stays.
var autoNames = []string{"Main", "Main HD", "HD", "SD"}

const copyNamesSQL = `SELECT v.id, v.title_id, v.label, v.folder_name, v.four_k, v.pick_rules_id,
	count(DISTINCT CASE WHEN h.lines >= 1440 THEN h.id END), count(DISTINCT CASE WHEN h.lines BETWEEN 720 AND 1439 THEN h.id END),
	count(DISTINCT CASE WHEN h.lines BETWEEN 1 AND 719 THEN h.id END), v.ask_line
	FROM versions v JOIN titles t ON t.id = v.title_id
	LEFT JOIN (SELECT s.version_id, f.id, CAST(coalesce(nullif(json_extract(f.media_info, '$.resolution'), ''), json_extract(f.quality, '$.resolution')) AS INTEGER) AS lines
		FROM slots s JOIN files f ON f.id = s.file_id AND f.state = 'present') h ON h.version_id = v.id
	WHERE t.kind IN ('movie', 'show') AND t.state != 'removed'
	GROUP BY v.id ORDER BY v.title_id, v.is_main DESC, v.id`

type copyName struct {
	id, title, rules int64
	label, folder    string
	fourK            bool
	uhd, hd, sd      int
	line             string
}

// quality is the name the copy's files give it, or while it has none the
// best its Pick rules take; "" leaves the name as it is.
func (c copyName) quality(best map[int64]string) string {
	switch {
	case c.fourK:
		return "4K"
	case c.uhd+c.hd+c.sd == 0:
		return best[c.rules]
	case c.uhd > c.hd && c.uhd > c.sd:
		return ""
	case c.sd > c.hd:
		return "SD"
	}
	return "HD"
}

// bestNames is what a waiting copy on each Pick rules set will hold. One that
// takes 4K may bring either, so it is not named before its file is there.
func bestNames(ctx context.Context, q database.Lister) (map[int64]string, error) {
	sets, err := database.Select[PickRules](ctx, q, "pick_rules", "1=1")
	if err != nil {
		return nil, err
	}
	out := map[int64]string{}
	for _, p := range sets {
		best := 0
		for _, step := range AllowedSteps(p.Body) {
			best = max(best, stepResolution(step))
		}
		switch {
		case best >= 720 && best < 1440:
			out[p.ID] = "HD"
		case best > 0 && best < 720:
			out[p.ID] = "SD"
		}
	}
	return out, nil
}

// CopyNames answers the new name of each copy whose name does not fit its
// quality. No two copies of a title get the same name, and a copy whose folder
// carries its name keeps it.
func CopyNames(ctx context.Context, q database.Lister) (map[int64]string, error) {
	best, err := bestNames(ctx, q)
	if err != nil {
		return nil, err
	}
	rows, err := q.QueryContext(ctx, copyNamesSQL)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	titles := [][]copyName{}
	for rows.Next() {
		var c copyName
		if err := rows.Scan(&c.id, &c.title, &c.label, &c.folder, &c.fourK, &c.rules, &c.uhd, &c.hd, &c.sd, &c.line); err != nil {
			return nil, err
		}
		if n := len(titles); n > 0 && titles[n-1][0].title == c.title {
			titles[n-1] = append(titles[n-1], c)
		} else {
			titles = append(titles, []copyName{c})
		}
	}
	out := map[int64]string{}
	for _, cs := range titles {
		// The 4K copy first: it may free the name another one takes.
		slices.SortStableFunc(cs, func(a, b copyName) int {
			if a.fourK == b.fourK {
				return 0
			}
			if a.fourK {
				return -1
			}
			return 1
		})
		for i, c := range cs {
			name := c.quality(best)
			if name == "" || name == c.label || c.line != "" || !slices.Contains(autoNames, c.label) || strings.HasSuffix(c.folder, " ["+c.label+"]") ||
				slices.ContainsFunc(cs, func(o copyName) bool { return o.id != c.id && strings.EqualFold(o.label, name) }) {
				continue
			}
			cs[i].label, out[c.id] = name, name
		}
	}
	return out, rows.Err()
}

// NameCopy renames a Version.
func NameCopy(ctx context.Context, tx *sql.Tx, id int64, name, by string) error {
	_, err := tx.ExecContext(ctx, "UPDATE versions SET label = ?, updated_at = ?, updated_by = ? WHERE id = ?", name, database.FormatTime(time.Now()), by, id)
	return err
}

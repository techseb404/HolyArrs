package mediafiles

import (
	"context"
	"database/sql"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
)

// Fork only. A movie whose main copy is the 4K one while a plain copy below
// 4K holds a file. Copies in a shared folder, a request line's own copies and
// a folder named after its copy's label are left as they are.
const hdMainSQL = `SELECT m.title_id, min(p.id) FROM versions m JOIN titles t ON t.id = m.title_id
	JOIN versions p ON p.title_id = m.title_id AND p.is_main = 0 AND p.four_k = 0 AND p.ask_line = '' AND p.shared_folder = 0
	JOIN slots s ON s.version_id = p.id JOIN files f ON f.id = s.file_id AND f.state = 'present'
	WHERE t.kind = 'movie' AND t.state != 'removed' AND m.is_main = 1 AND m.four_k = 1 AND m.ask_line = '' AND m.shared_folder = 0
	AND substr(p.folder_name, -length(p.label) - 3) != ' [' || p.label || ']'
	AND coalesce(nullif(json_extract(f.media_info, '$.resolution'), ''), json_extract(f.quality, '$.resolution') || 'p') != '2160p'
	GROUP BY m.title_id`

// HDMains answers, per movie to change, the copy that becomes its main one.
func HDMains(ctx context.Context, q database.Lister) (map[int64]int64, error) {
	rows, err := q.QueryContext(ctx, hdMainSQL)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]int64{}
	for rows.Next() {
		var title, version int64
		if err := rows.Scan(&title, &version); err != nil {
			return nil, err
		}
		out[title] = version
	}
	return out, rows.Err()
}

// MakeMain makes a Version its title's main copy, labelled Main when no
// other one is.
func MakeMain(ctx context.Context, tx *sql.Tx, titleID, versionID int64, by string) error {
	now := database.FormatTime(time.Now())
	if _, err := tx.ExecContext(ctx, "UPDATE versions SET is_main = (id = ?), updated_at = ?, updated_by = ? WHERE title_id = ? AND (is_main = 1 OR id = ?)", versionID, now, by, titleID, versionID); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, "UPDATE versions SET label = 'Main' WHERE id = ? AND NOT EXISTS (SELECT 1 FROM versions o WHERE o.title_id = ? AND o.label = 'Main' COLLATE NOCASE)", versionID, titleID)
	return err
}

package discover

import (
	"context"
	"database/sql"
)

// homeSizesSQL adds up the files of every Version, not only the main one: a
// second copy takes disk space too. A file is counted once however many
// episodes it covers, and only while something the Library lists has it.
func homeSizesSQL(where string) string {
	return `SELECT t.kind, sum(f.size) FROM titles t
		JOIN versions v ON v.title_id = t.id
		JOIN files f ON f.version_id = v.id
		WHERE ` + where + ` AND f.state = 'present' AND EXISTS (
			SELECT 1 FROM slots s JOIN items i ON i.id = s.item_id
			WHERE s.file_id = f.id AND s.state IN ('in_library', 'better_wanted') AND i.dropped_at IS NULL
			AND (i.part_id IS NULL OR EXISTS (SELECT 1 FROM parts x WHERE x.id = i.part_id AND x.title_id = i.title_id AND x.dropped_at IS NULL AND (x.kind != 'album' OR x.included = 1))))
		GROUP BY t.kind`
}

// homeSizes is the disk space the Library uses, per kind.
func homeSizes(ctx context.Context, db *sql.DB, where string, args []any) (map[string]int64, error) {
	rows, err := db.QueryContext(ctx, homeSizesSQL(where), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int64{}
	for rows.Next() {
		var kind string
		var size int64
		if err := rows.Scan(&kind, &size); err != nil {
			return nil, err
		}
		out[kind] = size
	}
	return out, rows.Err()
}

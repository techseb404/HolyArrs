package mediafiles

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
)

// CopyFiles is one Version of a movie or show with how many files it holds
// and how many of them are 4K, by their own picture where it was read, else by their name.
type CopyFiles struct {
	ID, TitleID   int64
	Kind, Label   string
	Folder        string
	AskLine       string
	IsMain, FourK bool
	UHD, Files    int
}

// Holds4K says the copy's files make it a 4K one: a movie's file, or most of
// a show's.
func (c CopyFiles) Holds4K() bool { return c.UHD*2 > c.Files }

// InFolderName says the copy's folder ends in its label, which a rename
// looks for, so the label has to stay.
func (c CopyFiles) InFolderName() bool { return strings.HasSuffix(c.Folder, " ["+c.Label+"]") }

const copyFilesSQL = `SELECT v.id, v.title_id, t.kind, v.label, v.folder_name, v.ask_line, v.is_main, v.four_k,
	count(DISTINCT CASE WHEN coalesce(nullif(json_extract(f.media_info, '$.resolution'), ''), json_extract(f.quality, '$.resolution') || 'p') = '2160p' THEN f.id END),
	count(DISTINCT f.id)
	FROM versions v JOIN titles t ON t.id = v.title_id
	LEFT JOIN slots s ON s.version_id = v.id
	LEFT JOIN files f ON f.id = s.file_id AND f.state = 'present'
	WHERE t.kind IN ('movie', 'show') AND t.state != 'removed' AND (? = 0 OR t.id = ?)
	GROUP BY v.id ORDER BY v.title_id, v.is_main DESC, v.id`

// CopiesByTitle reads the Versions of a title, or of every title with 0, the
// main one of each title first.
func CopiesByTitle(ctx context.Context, q database.Lister, titleID int64) ([][]CopyFiles, error) {
	rows, err := q.QueryContext(ctx, copyFilesSQL, titleID, titleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out [][]CopyFiles
	for rows.Next() {
		var c CopyFiles
		if err := rows.Scan(&c.ID, &c.TitleID, &c.Kind, &c.Label, &c.Folder, &c.AskLine, &c.IsMain, &c.FourK, &c.UHD, &c.Files); err != nil {
			return nil, err
		}
		if n := len(out); n > 0 && out[n-1][0].TitleID == c.TitleID {
			out[n-1] = append(out[n-1], c)
		} else {
			out = append(out, []CopyFiles{c})
		}
	}
	return out, rows.Err()
}

const markFourKSQL = "UPDATE versions SET four_k = 1, label = ?, updated_at = ?, updated_by = ? WHERE id = ?"

// MarkFourK marks a Version as its title's 4K copy, under label.
func MarkFourK(ctx context.Context, tx *sql.Tx, id int64, label, by string) error {
	_, err := tx.ExecContext(ctx, markFourKSQL, label, database.FormatTime(time.Now()), by, id)
	return err
}

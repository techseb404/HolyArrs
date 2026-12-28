package mediafiles

import (
	"context"
	"strconv"
	"strings"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
)

const slotPictureSQL = `SELECT coalesce(json_extract(i.numbers, '$.season'), 0), coalesce(json_extract(i.numbers, '$.episode'), 0),
	coalesce(json_extract(f.media_info, '$.resolution'), ''), coalesce(json_extract(f.quality, '$.resolution'), 0),
	CASE WHEN (SELECT count(*) FROM versions o WHERE o.title_id = v.title_id) > 1 THEN v.label ELSE '' END
	FROM slots s JOIN files f ON f.id = s.file_id JOIN items i ON i.id = s.item_id JOIN versions v ON v.id = s.version_id
	WHERE s.id = ?`

// SlotPicture is the picture of the file in a Slot, for a message about it.
type SlotPicture struct {
	// Season and Episode are 0 for a movie.
	Season, Episode int
	// Lines is the picture height (2160), 0 when it is not known.
	Lines int
	// Copy is the Version's label, "" when the title has only one.
	Copy string
}

// SlotPictureOf reads a Slot's file; one without a file is an error. What the
// file itself says beats what its release name says.
func SlotPictureOf(ctx context.Context, q database.Querier, slotID int64) (SlotPicture, error) {
	var p SlotPicture
	var read string
	var named int
	if err := q.QueryRowContext(ctx, slotPictureSQL, slotID).Scan(&p.Season, &p.Episode, &read, &named, &p.Copy); err != nil {
		return p, err
	}
	n, err := strconv.Atoi(strings.TrimSuffix(read, "p"))
	if err != nil || n <= 0 {
		n = named
	}
	p.Lines = n
	return p, nil
}

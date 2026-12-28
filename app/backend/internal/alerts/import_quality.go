package alerts

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
)

// placed is what an import message says about the files it placed.
type placed struct {
	// lines is each file's picture height by season and episode; a movie's
	// is at 0, 0.
	lines map[[2]int]int
	// copies are the copies the files went to, empty for a title with one.
	copies []string
}

// placedIn reads the picture and copy of the files in Slots.
func placedIn(ctx context.Context, db database.Querier, slotIDs []int64) placed {
	p := placed{lines: map[[2]int]int{}}
	for _, id := range slotIDs {
		f, err := mediafiles.SlotPictureOf(ctx, db, id)
		if err != nil {
			continue
		}
		if f.Lines > 0 {
			p.lines[[2]int{f.Season, f.Episode}] = f.Lines
		}
		if f.Copy != "" && !slices.Contains(p.copies, f.Copy) {
			p.copies = append(p.copies, f.Copy)
		}
	}
	return p
}

// tail is " · 4K" for a subject, about the given episodes or, with none, all
// the files. Files of several qualities are named best first.
func (p placed) tail(eps ...Episode) string {
	var found []int
	add := func(n int) {
		if n > 0 && !slices.Contains(found, n) {
			found = append(found, n)
		}
	}
	for _, e := range eps {
		add(p.lines[[2]int{e.Season, e.Number}])
	}
	if len(eps) == 0 {
		for _, n := range p.lines {
			add(n)
		}
	}
	if len(found) == 0 {
		return ""
	}
	slices.Sort(found)
	slices.Reverse(found)
	words := make([]string, len(found))
	for i, n := range found {
		words[i] = pictureWord(n)
	}
	return " · " + strings.Join(words, ", ")
}

// copyLine names the copy the files went to, on a line of its own.
func (p placed) copyLine() string {
	if len(p.copies) == 0 {
		return ""
	}
	return "\nversion: " + strings.Join(p.copies, ", ")
}

func pictureWord(lines int) string {
	if lines == 2160 {
		return "4K"
	}
	return strconv.Itoa(lines) + "p"
}

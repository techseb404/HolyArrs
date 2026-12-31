package main

import (
	"testing"

	"github.com/HolyArrs/holyarrs/app/backend/internal/requests"
)

func TestFourKRulesOf(t *testing.T) {
	rules := fourKRulesOf(requests.Settings{PickRulesID: 1, FourKPickRulesID: 2, ShowPickRulesID: 3, ShowFourKPickRulesID: 4, ShowAnimePickRulesID: 5, ShowAnimeFourKPickRulesID: 6})
	for _, c := range []struct {
		kind  string
		on    int64
		to    int64
		plain bool
	}{{"movie", 1, 2, true}, {"movie", 2, 2, false}, {"movie", 9, 2, false}, {"show", 3, 4, true}, {"show", 5, 6, true}, {"show", 6, 4, false}} {
		if to, plain := rules(c.kind, c.on); to != c.to || plain != c.plain {
			t.Errorf("%+v: %d %v", c, to, plain)
		}
	}
}

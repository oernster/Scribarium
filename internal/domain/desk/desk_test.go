package desk

import (
	"testing"
	"time"

	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/ink"
)

var day = dates.Date{Year: 2026, Month: time.May, Day: 12}

// FR-090: a thing is refused where it could not have been entered.
func TestAThingThatCouldHaveBeenEntered(t *testing.T) {
	t.Parallel()
	for what, of := range map[string]struct {
		thing Thing
		valid bool
	}{
		"a pen with nothing said of it": {Thing{N: 1, Since: day}, true},
		"a paper":                       {Thing{N: 2, Sort: Paper, Since: day}, true},
		"one with no number":            {Thing{Since: day}, false},
		"one of a sort there is not":    {Thing{N: 1, Sort: Sorts, Since: day}, false},
		"one below the first sort":      {Thing{N: 1, Sort: -1, Since: day}, false},
		"one with no day":               {Thing{N: 1}, false},
		"a day not of the calendar":     {Thing{N: 1, Since: dates.Date{Year: 2026, Month: time.February, Day: 30}}, false},
	} {
		if got := of.thing.Valid(); got != of.valid {
			t.Errorf("%s: %v", what, got)
		}
	}
}

// FR-093: of a thing deleted while sessions name it its name and its kind stay, nothing else.
func TestWhatIsLeftOfAThing(t *testing.T) {
	t.Parallel()
	of := Thing{Sort: Ink, Name: ink.Words{Typed: "blue black"}, Maker: ink.Words{Typed: "a firm"}, Tip: ink.Words{Typed: "steel"}, Kind: Kind{ID: "dye-ink", Name: "Dye ink"}, Since: day}.Numbered(7)
	left := of.Left()
	if !left.Gone || left.Name.Typed != "blue black" || left.Kind.Name != "Dye ink" || left.Sort != Ink || !left.Maker.Empty() || !left.Tip.Empty() {
		t.Errorf("left is %+v", left)
	}
	if left.Number() != 7 || left.On() != day || !left.Valid() {
		t.Errorf("it is entry %d of %v", left.Number(), left.On())
	}
}

// FR-091: a session keeps a word for each quality, taken back by choosing it again.
func TestWhatIsSaidOfASession(t *testing.T) {
	t.Parallel()
	s := Session{Date: day}.Numbered(3).Using(Paper, 5).Saying(Flow, 2).Saying(Stars, 9)
	if s.Number() != 3 || s.On() != day || s.Used != [Sorts]int{Paper: 5} || s.Said != [Qualities]int{Flow: 2, Stars: 5} || !s.Valid() {
		t.Errorf("%+v", s)
	}
	if s = s.Saying(Flow, 2); s.Said[Flow] != 0 {
		t.Error("the word chosen again is still chosen")
	}
	for what, bad := range map[string]Session{
		"no number": {Date: day}, "no day": {N: 1}, "a thing below none": {N: 1, Date: day, Used: [Sorts]int{Ink: -1}},
		"six stars": {N: 1, Date: day, Said: [Qualities]int{Stars: 6}}, "a word below none": {N: 1, Date: day, Said: [Qualities]int{Feel: -1}},
	} {
		if bad.Valid() {
			t.Errorf("%s is taken", what)
		}
	}
}

// FR-091: the sessions of one pen are those it was used in.
func TestTheSessionsWithAThing(t *testing.T) {
	t.Parallel()
	all := []Session{{N: 1, Used: [Sorts]int{Pen: 4}}, {N: 2, Used: [Sorts]int{Ink: 5}}, {N: 3, Used: [Sorts]int{Pen: 4, Ink: 5}}}
	if got := With(all, 4); len(got) != 2 || got[0].N != 1 || got[1].N != 3 {
		t.Errorf("%+v", got)
	}
}

package application

import (
	"fmt"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/text"

	"scribarium/internal/domain/desk"
)

// What the pages of the reader's desk say.
const (
	staysHere   = "What you write stays on this tablet."
	samplesSaid = "Every sample was drawn on this tablet. It does not show the ink. " + staysHere
	// SampleSaid stands over the paper of every sample (FR-092).
	SampleSaid = "Drawn on this tablet. It does not show the ink."
	// NoStars is said of a session with none and NotSaid of what was left out.
	NoStars = "no stars"
	NotSaid = "not said"

	dayForm = "2 January 2006"
	unnamed = "no name yet"
	notUsed = "none"

	notRead    = "What was on your desk could not be read. The old file is kept beside a new one."
	notDeleted = "Not deleted: it could not be written. All of it is as it was."
	notKept    = "Not saved: it could not be written. What you entered is still here."
)

// owned are the words for each sort: one of them, one with its article, many of them and the list.
var owned = [desk.Sorts]struct{ one, a, many string }{
	desk.Pen: {"pen", "a pen", "Pens"}, desk.Ink: {"ink", "an ink", "Inks"}, desk.Paper: {"paper", "a paper", "Papers"},
}

// chosen are the words for each quality from the least; label is what they are said of, whole
// where there is room for it.
var chosen = [desk.Qualities]struct {
	label, whole string
	words        []string
}{
	desk.Flow:    {"Flow", "How it flowed", []string{"Skipped", "Dry", "Even", "Wet"}},
	desk.Feel:    {"Feel", "How it felt", []string{"Scratchy", "Rough", "Smooth", "Glassy"}},
	desk.Feather: {"Feathered", "How far it feathered", []string{"Not at all", "A little", "Far"}},
	desk.Stars:   {"Stars", "Stars", []string{"1", "2", "3", "4", "5"}},
}

// Named is what the reader called something, by hand or typed; Else is said where they did not.
type Named struct {
	Words ink.Words
	Else  string
}

// Blank reports whether nothing is there.
func (n Named) Blank() bool { return n.Words.Empty() && n.Else == "" }

func namedOr(w ink.Words, others string) Named {
	if !w.Empty() {
		others = ""
	}
	return Named{w, others}
}

// kindOf is what a thing is said to be; others where it is not said.
func kindOf(k desk.Kind, others string) Named {
	if k.ID != "" {
		return Named{Else: k.Name}
	}
	return namedOr(k.Own, others)
}

// nameOf is a thing's name as the reader gave it, else its kind.
func nameOf(t desk.Thing) Named {
	if t.Name.Empty() {
		return kindOf(t.Kind, unnamed)
	}
	return Named{Words: t.Name}
}

// calledThing is a thing's name in letters, for a list: a name written by hand is not read.
func calledThing(t desk.Thing) string {
	switch {
	case t.Name.Typed != "":
		return t.Name.Typed
	case t.Kind.ID != "":
		return t.Kind.Name + " of yours"
	case t.Kind.Own.Typed != "":
		return t.Kind.Own.Typed + " of yours"
	}
	return text.Capital(owned[t.Sort].a) + " of yours"
}

// said is what was chosen of how a session wrote, in words.
func said(s desk.Session) string {
	var out []string
	add := func(q desk.Quality, before string) {
		if n := s.Said[q]; n > 0 {
			out = append(out, before+strings.ToLower(chosen[q].words[n-1]))
		}
	}
	add(desk.Flow, "flow ")
	add(desk.Feel, "")
	add(desk.Feather, "feathered ")
	return text.Capital(strings.Join(out, ", "))
}

// sessionsCounted is how many there are, in words.
func sessionsCounted(n int) string {
	switch n {
	case 0:
		return "no sessions"
	case 1:
		return "1 session"
	}
	return atlas.Count(n) + " sessions"
}

// goesWith is what goes with a thing that is deleted and what stays of it (FR-093).
func goesWith(note bool, sessions int) string {
	var out []string
	if note {
		out = append(out, "Its note goes with it.")
	}
	switch {
	case sessions == 1:
		out = append(out, "Its one session stays and still shows its name.")
	case sessions > 1:
		out = append(out, fmt.Sprintf("Its %s stay and still show its name.", sessionsCounted(sessions)))
	}
	if len(out) == 0 {
		out = append(out, "Nothing else goes with it.")
	}
	return strings.Join(out, " ")
}

// kindGroup is a group of the kinds a thing may be said to be.
type kindGroup struct {
	name  string
	kinds []desk.Kind
}

// notToWriteWith are the families of the Collection that hold no pen to keep on a desk: what
// copies, what a screen reads and what stands beside the pens.
var notToWriteWith = []string{"copying", "digital-pens", "tools-of-the-desk"}

// usualFamily is the one whose kinds show where none is chosen yet.
const usualFamily = "reservoir-pens"

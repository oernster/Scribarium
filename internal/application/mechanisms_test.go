package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/outlines"

	. "scribarium/internal/application"
	"scribarium/internal/domain/collection"
	"scribarium/internal/domain/mechanisms"
	"scribarium/testkit"
)

// atStage is the page of a mechanism at a stage, from 1.
func atStage(d desk, id string, stage int) MechanismPage {
	d.SeeMechanism(id)
	d.Move(stage - 1)
	return d.TheMechanism()
}

// said is a sentence with a source of its own.
func said(words ...string) cited.Words {
	return cited.Words{Sentences: words, From: cited.Source{Name: "A book", Licence: "CC0"}}
}

// withMechanisms is a desk over some mechanisms alone.
func withMechanisms(all []mechanisms.Mechanism, drawings map[string]*mechanisms.Drawing) desk {
	d := opened()
	of := testkit.Sources()
	of.Mechanisms = mechanisms.New(all, drawings)
	of.Collection = collection.New(nil, nil, nil)
	d.Desk = Open(of, d.own.Kept(), d.kept, d.books, d.log)
	return d
}

// FR-030: six groups hold every mechanism, each in one of them; there are at least 25.
func TestEveryMechanismIsInOneGroup(t *testing.T) {
	t.Parallel()
	const groups, least = 6, 25
	d := opened()
	of, seen, staged := d.TheMechanisms(), map[string]bool{}, 0
	same(t, "groups", len(of.Groups), groups)
	for _, g := range of.Groups {
		same(t, "a group has a name", g.Name != "", true)
		for _, c := range g.Of {
			same(t, c.ID+" comes once", seen[c.ID], false)
			seen[c.ID] = true
			if c.Stages > 0 {
				staged++
				same(t, c.ID+" has a small drawing", len(c.Small.Parts) > 0, true)
			}
			d.OpenMechanism(c.At)
			same(t, "what its card opens", d.Head().Title, c.Name)
			d.Show(Mechanisms)
		}
	}
	same(t, "all of them", len(seen), len(d.Mechanisms.All()))
	same(t, "enough", len(seen) >= least, true)
	same(t, "the note counts them", strings.HasPrefix(of.Note, "9 of the ") && staged == 9, true)
}

// FR-030: a card leaves out what lies round the pen and shows the ballpoint from near.
func TestTheSmallDrawings(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, g := range d.TheMechanisms().Groups {
		for _, c := range g.Of {
			for _, p := range c.Small.Parts {
				same(t, c.ID+" with its "+p.Name, slices.Contains([]string{"ink bottle", "ink in the bottle", "bubble of air", "line on the paper"}, p.Name), false)
			}
			if c.ID == "ballpoint" {
				same(t, "the ballpoint's box", c.Small.Box, d.Mechanisms.Drawing(c.ID).Views[mechanisms.Near])
				same(t, "it stands", c.Small.Lying, false)
			}
		}
	}
}

// FR-032: the stages come one at a time; the last leads to the first and the first back to the
// last. Each has its own name.
func TestTheStagesGoRound(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, m := range d.Mechanisms.All() {
		d.SeeMechanism(m.ID)
		first := d.TheMechanism()
		if first.Stages == 0 {
			continue
		}
		seen := map[string]bool{}
		for n := range first.Stages {
			of := d.TheMechanism()
			same(t, m.ID+"'s stage", of.Stage, n+1)
			same(t, m.ID+" names its stage once", seen[of.Title], false)
			same(t, m.ID+"'s name is in it", strings.HasPrefix(of.Title, m.Name+": "), true)
			same(t, "its drawing stays where it was", of.Works.Box, first.Works.Box)
			seen[of.Title] = true
			d.Move(1)
		}
		same(t, "after the last", d.TheMechanism().Stage, 1)
		d.Move(-1)
		same(t, "before the first", d.TheMechanism().Stage, first.Stages)
	}
}

// FR-032: ink comes into the piston filler as the piston goes away from the nib. The arrow
// that shows it points up the pen. Air has its own word.
func TestThePistonFillerDrawsInkIn(t *testing.T) {
	t.Parallel()
	d := opened()
	foot := func(of MechanismPage, name string) (low, high float64, there bool) {
		low, high = 1e9, -1e9
		for _, p := range of.Works.Parts {
			if p.Name == name {
				for _, at := range p.Shapes[0].Outline {
					low, high, there = min(low, at[1]), max(high, at[1]), true
				}
			}
		}
		return low, high, there
	}
	before, after := atStage(d, "piston_filler", 3), atStage(d, "piston_filler", 4)
	low, _, _ := foot(before, "piston")
	up, _, _ := foot(after, "piston")
	same(t, "the piston goes away from the nib", up > low, true)
	_, _, had := foot(before, "ink in the pen")
	_, top, has := foot(after, "ink in the pen")
	same(t, "ink comes in", !had && has, true)
	same(t, "it stays under the piston", top <= up, true)
	words := []string{}
	for _, n := range after.Names {
		if n.Number == 0 {
			words = append(words, n.Words)
		}
	}
	slices.Sort(words)
	same(t, "the words of the arrows", strings.Join(words, "; "), "ink goes in; knob is turned; piston goes back")
	for _, a := range after.Arrows {
		if a.What == mechanisms.OfInk {
			same(t, "the ink goes up", a.Points[len(a.Points)-1][1] > a.Points[0][1], true)
		}
	}
	same(t, "what the larger part tells", after.Closer.Key[0].Words+" "+after.Closer.Key[1].Words, "Air: the piston takes it along. Ink: it follows the piston.")
	same(t, "with nothing moving", len(before.Closer.Arrows), 0)
	same(t, "and no ink", len(before.Closer.Key), 1)
	full := atStage(d, "piston_filler", 5)
	same(t, "the pen is full", full.Closer.Key[len(full.Closer.Key)-1].Words, "Ink")
}

// FR-032: every arrow of ink and of air has its word beside it.
func TestInkAndAirHaveTheirWord(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, m := range d.Mechanisms.All() {
		d.SeeMechanism(m.ID)
		for range d.TheMechanism().Stages {
			of := d.TheMechanism()
			for _, a := range of.Arrows {
				for what, word := range map[mechanisms.Moving]string{mechanisms.OfInk: "ink", mechanisms.OfAir: "air"} {
					named := slices.ContainsFunc(of.Names, func(n PartName) bool { return n.Number == 0 && strings.HasPrefix(n.Words, word+" ") })
					same(t, of.Title+", "+word, a.What != what || named, true)
				}
			}
			d.Move(1)
		}
	}
}

// FR-031: every part that is named has a number; a name has the same one at every stage and shares
// it with no other.
func TestEveryNumberedPartHasAName(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, m := range d.Mechanisms.All() {
		d.SeeMechanism(m.ID)
		names, numbers := map[int]string{}, map[string]int{}
		for range d.TheMechanism().Stages {
			for _, n := range d.TheMechanism().Names {
				if n.Number == 0 {
					continue
				}
				same(t, "a name", n.Words != "", true)
				if was, ok := names[n.Number]; ok {
					same(t, m.ID+"'s number", was, n.Words)
				}
				if was, ok := numbers[n.Words]; ok {
					same(t, m.ID+"'s "+n.Words, was, n.Number)
				}
				names[n.Number], numbers[n.Words] = n.Words, n.Number
			}
			d.Move(1)
		}
		for n := range len(names) {
			same(t, m.ID+" leaves out no number", names[n+1] != "", true)
		}
	}
}

// FR-031: each kind, maker and principle joined to a mechanism is named and opened by a tap;
// FR-009: none of them changes what is chosen elsewhere.
func TestAMechanismLeadsOn(t *testing.T) {
	t.Parallel()
	d := opened()
	subject := map[string]Subject{"Kind": Collection, "Maker": Makers, "Science": Science}
	seen := map[string]bool{}
	for _, m := range d.Mechanisms.All() {
		d.SeeMechanism(m.ID)
		same(t, "how many", len(d.TheMechanism().Also), len(d.Collection.WorkingBy(m.ID))+len(d.Makers.Behind(m.ID))+len(d.Science.In(m.ID)))
		for i, w := range d.TheMechanism().Also {
			d.SeeMechanism(m.ID)
			before := d.Page().Laboratory
			d.FollowMechanism(i)
			same(t, w.Name+"'s subject", d.Page().Subject, subject[w.Sort])
			same(t, "the experiments", d.Page().Laboratory, before)
			seen[w.Sort] = true
		}
	}
	same(t, "the sorts", len(seen), len(subject))
}

// FR-033: what has one drawing has no stage, no arrow to another and nothing that tells of one.
func TestAStillHasNoStages(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, m := range d.Mechanisms.All() {
		if d.Mechanisms.Drawing(m.ID) != nil {
			continue
		}
		d.SeeMechanism(m.ID)
		of, before := d.TheMechanism(), d.Page()
		d.Move(1)
		same(t, m.ID+" after an arrow", d.Page(), before)
		same(t, m.ID+" has none", of.Stages == 0 && of.Title == "" && len(of.Arrows) == 0 && of.Closer == nil, true)
		same(t, "its name among the bookmarks", strings.Contains(d.TheMechanism().ID+d.Head().Title, "stage"), false)
	}
}

// FR-034: the words under a drawing.
func TestWhatADrawingIs(t *testing.T) {
	t.Parallel()
	same(t, "it explains", strings.Join(ItExplains[:], " "), "This drawing explains. It is not to scale and not of any one maker's pen.")
}

// FR-035: the sensed pen and the electronic paper have a page each. Whatever is told of a pen on a
// screen names its source; no word of the app's own speaks of the tablet.
func TestTheTabletsPens(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, m := range d.Mechanisms.Of(mechanisms.Sensed) {
		d.SeeMechanism(m.ID)
		sourced := map[string]bool{}
		for _, w := range slices.Concat(m.Explains, m.History, m.Disputed, m.Forms) {
			for _, s := range w.Sentences {
				sourced[s] = w.From.Name != "" && w.From.Address != ""
			}
		}
		for _, p := range m.Parts {
			for _, s := range p.Words.Sentences {
				sourced[s] = p.Words.From.Name != "" && p.Words.From.Address != ""
			}
		}
		for _, p := range m.Steps {
			for _, s := range p.Words.Sentences {
				sourced[s] = p.Words.From.Name != "" && p.Words.From.Address != ""
			}
		}
		for range max(1, d.TheMechanism().Stages) {
			of := d.TheMechanism()
			for _, group := range of.Told {
				for _, s := range group {
					same(t, m.ID+" has a source for "+s, sourced[s], true)
				}
			}
			for _, n := range of.Names {
				same(t, "a name speaks of the tablet", strings.Contains(strings.ToLower(n.Words), "remarkable"), false)
			}
			d.Move(1)
		}
	}
	same(t, "the sensed pen", d.Mechanisms.One("electromagnetic_resonance") != nil, true)
}

// FR-006, FR-013: each has its notebook; a stage is told apart among the bookmarks; its article is
// asked for by the page its words come from.
func TestAMechanismsNotebookAndName(t *testing.T) {
	t.Parallel()
	d := opened()
	atStage(d, "piston_filler", 4)
	same(t, "its article", d.Article() != "", true)
	d.Keep()
	after := opened(d.kept.State.Bookmarks...)
	rows, _ := after.Bookmarks()
	same(t, "its bookmark", rows[0].Name, "Piston filler, stage 4")
	after.Return(0)
	same(t, "the stage kept", after.TheMechanism().Stage, 4)
	same(t, "there is something to write in", d.Head().Notes != "", true)
	d.Show(Mechanisms)
	same(t, "the list has none", d.Head().Notes, "")
	same(t, "a page leads to the list", d.Inner(), false)
}

// FR-002: a page's credit names the patents its drawing is after and the sources of its words.
func TestACreditNamesThePatents(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeMechanism("piston_filler")
	same(t, "after one", d.Head().Credit, "Drawing: after US patent 1,706,616 (Theodor Kovacs, 1929). Words: Wikipedia, CC BY-SA 4.0.")
	d.SeeMechanism("nib_and_feed")
	same(t, "after three", d.Head().Credit, "Drawing: after US patents 2,612,867 (1952), 2,681,041 (1954) and 293,545 (1884). Words: Wikipedia, CC BY-SA 4.0.")
}

// FR-031, FR-005: a sentence is told once; what is said of a stage stands with that stage alone;
// who made it stands with what is said against that. With every one by stages the note says no
// more; nothing is told of what has no words.
func TestWhatIsTold(t *testing.T) {
	t.Parallel()
	all := []mechanisms.Mechanism{
		{ID: "a", Name: "Pen a", Explains: []cited.Words{said("One.", "Two.")}, Steps: []mechanisms.Step{{Words: said("Two."), Stages: []int{2}}, {Words: said("One.")}},
			History: []cited.Words{said("By him.")}, Disputed: []cited.Words{said("By her.")}, Forms: []cited.Words{said("Of tin.")}},
		{ID: "b", Name: "Pen b", Explains: []cited.Words{said("Bent.")}, History: []cited.Words{said("Bent.")}, Disputed: []cited.Words{said("Bent.")}},
	}
	bar := func(from float64) outlines.Part {
		return outlines.Part{Name: "bar", Shapes: []outlines.Shape{{Outline: []outlines.Point{{from, 0}, {from + 2, 0}, {from + 2, 1}, {from, 1}}}}}
	}
	stages := []mechanisms.Stage{
		{Name: "In", Parts: []mechanisms.Part{{Part: bar(0)}}, Arrows: []mechanisms.Arrow{{What: "smoke", Points: []outlines.Point{{0, 0}, {1, 1}}}}},
		{Name: "Out", Parts: []mechanisms.Part{{Part: bar(1)}}},
	}
	drawing := &mechanisms.Drawing{Views: map[string]mechanisms.Box{mechanisms.Whole: {-1, -1, 4, 2}}, Stages: stages}
	d := withMechanisms(all, map[string]*mechanisms.Drawing{"a": drawing, "b": drawing})
	same(t, "the note", d.TheMechanisms().Note, "2 of the 2 go by stages, one tap apart.")
	of := atStage(d, "a", 2)
	same(t, "the title", of.Title, "Pen a: out")
	same(t, "said of the stage", strings.Join(of.Said, " "), "Two.")
	var told []string
	for _, g := range of.Told {
		told = append(told, strings.Join(g, " "))
	}
	same(t, "told of it", strings.Join(told, "|"), "One.|By him. By her.|Of tin.")
	same(t, "an arrow of what has no word", len(atStage(d, "a", 1).Names), 0)
	same(t, "told once", len(atStage(d, "b", 1).Told), 1)
	same(t, "with no piston", len(d.TheFront().Mechanisms.Drawn), 0)
}

// FR-001: the front page's tile shows two ways to fill at a stage with the quill where that is there.
func TestTheMechanismsTile(t *testing.T) {
	t.Parallel()
	d := opened()
	of := d.TheFront().Mechanisms
	same(t, "two of them", len(of.Drawn), 2)
	same(t, "the quill", of.Quill, d.Mechanisms.One("cut_quill") != nil)
}

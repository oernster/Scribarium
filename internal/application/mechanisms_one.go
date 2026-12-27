package application

import (
	"slices"
	"strings"
	"unicode/utf8"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/outlines"

	"scribarium/internal/domain/mechanisms"
)

// ItExplains says of every drawing what it is (FR-034), in two halves for where one line has no
// room for both.
var ItExplains = [2]string{"This drawing explains.", "It is not to scale and not of any one maker's pen."}

// MechanismPage is one mechanism (FR-031). Stage counts from 1 of Stages, which is 0 for one drawn
// once (FR-033): the painter has that drawing and the names of its parts by the ID.
type MechanismPage struct {
	ID            string
	Stage, Stages int
	Works         Works
	Arrows        []mechanisms.Arrow
	Names         []PartName
	Closer        *Closer // nil for none

	Title string // of the stage
	Said  []string
	// Told are the sentences of the mechanism. Those of one group stand together or not at all.
	Told [][]string
	Also []Way
}

// Closer is a part of a drawing larger, with what tells ink from air in it.
type Closer struct {
	Works
	Title  string
	Arrows []mechanisms.Arrow
	Key    []Told
}

// Told is what a matter of the drawing is and does; Goes is whether an arrow shows it.
type Told struct {
	Of    mechanisms.Matter
	Words string
	Goes  bool
}

// Way is a page a mechanism leads to, with the sort of thing it is about.
type Way struct{ Sort, Name string }

// sortedWay is a way with what a tap on it does.
type sortedWay struct {
	Way
	see func()
}

// TheMechanism is that page.
func (d *Desk) TheMechanism() MechanismPage {
	m, stage := d.Mechanisms.One(d.page.Mechanisms.Mechanism), d.page.Mechanisms.Stage+1
	of := MechanismPage{ID: m.ID, Told: toldOfMechanism(m)}
	for _, w := range d.waysFrom(m) {
		of.Also = append(of.Also, w.Way)
	}
	drawing := d.Mechanisms.Drawing(m.ID)
	if drawing == nil {
		return of
	}
	now := drawing.Stages[stage-1]
	of.Stage, of.Stages = stage, len(drawing.Stages)
	of.Works = Works{Parts: now.Parts, Box: framed(drawing), Air: drawing.Air}
	of.Arrows, of.Names = waysOf(now.Arrows), namesOf(m.ID, drawing, stage, of.Works.Box)
	of.Title = m.Name + ": " + lowered(now.Name)
	for _, w := range m.Said(stage) {
		of.Said = append(of.Said, strings.Join(w.Sentences, " "))
	}
	if m.ID == piston {
		of.Closer = whereInkComesIn(drawing, now)
	}
	return of
}

// lowered is words that go on a line: their first letter is a small one.
func lowered(words string) string {
	_, n := utf8.DecodeRuneInString(words)
	return strings.ToLower(words[:n]) + words[n:]
}

// waysOf are arrows with their points as they are drawn.
func waysOf(of []mechanisms.Arrow) (out []mechanisms.Arrow) {
	for _, a := range of {
		out = append(out, mechanisms.Arrow{What: a.What, Points: wayOf(a)})
	}
	return out
}

// toldOfMechanism are the sentences told of one, each once. What is said of a stage stands with
// that stage alone. Who made it stands with what others say of that.
func toldOfMechanism(m *mechanisms.Mechanism) (out [][]string) {
	seen := map[string]bool{}
	for _, s := range m.Steps {
		if len(s.Stages) > 0 {
			for _, w := range s.Words.Sentences {
				seen[w] = true
			}
		}
	}
	fresh := func(of []cited.Words) (all []string) {
		for _, w := range of {
			for _, s := range w.Sentences {
				if !seen[s] {
					seen[s] = true
					all = append(all, s)
				}
			}
		}
		return all
	}
	each := func(of []cited.Words) {
		for _, s := range fresh(of) {
			out = append(out, []string{s})
		}
	}
	each(m.Explains)
	if len(m.Disputed) == 0 {
		each(m.History)
	} else if together := fresh(slices.Concat(m.History, m.Disputed)); len(together) > 0 {
		out = append(out, together)
	}
	each(wordsOfMechanism(m)) // what is left: its parts, what it does, its other forms
	return out
}

// waysFrom are the kinds, the people and firms and the principles joined to a mechanism.
func (d *Desk) waysFrom(m *mechanisms.Mechanism) (out []sortedWay) {
	for _, k := range d.Collection.WorkingBy(m.ID) {
		out = append(out, sortedWay{Way{"Kind", k.Name}, func() { d.SeeKind(k.ID) }})
	}
	for _, w := range d.Makers.Behind(m.ID) {
		out = append(out, sortedWay{Way{"Maker", w.Name}, func() { d.SeeMaker(w.ID) }})
	}
	for _, p := range d.Science.In(m.ID) {
		out = append(out, sortedWay{Way{"Science", p.Title}, func() { d.SeePrinciple(p.ID) }})
	}
	return out
}

// FollowMechanism opens the page of that place among those the mechanism showing leads to.
func (d *Desk) FollowMechanism(i int) {
	d.waysFrom(d.Mechanisms.One(d.page.Mechanisms.Mechanism))[i].see()
}

// piston is the mechanism whose drawing is shown closer as well, with the parts that takes.
const (
	piston      = "piston_filler"
	pistonPart  = "piston"
	inkInThePen = "ink in the pen"
)

// whereInkComesIn is the foot of the piston filler's barrel at a stage, larger. While ink comes
// in it says what the ink and the air do; the air is what the stage leaves between the two.
func whereInkComesIn(d *mechanisms.Drawing, now mechanisms.Stage) *Closer {
	const (
		middle, half = 24.4, 7.5 // of the part that shows, up the pen
		aside, clear = 2.6, .1   // of the arrows of the air
		from, to     = 18.6, 24.6
	)
	of := &Closer{Works: Works{Parts: now.Parts, Box: mechanisms.Box{-half, middle - half, half, middle + half}, Air: d.Air}, Title: "Where the ink comes in"}
	bare := now.Bare()
	foot, ink := partBox(bare.Of(pistonPart))[boxFoot], d.Air[boxFoot]
	comes := slices.ContainsFunc(now.Arrows, func(a mechanisms.Arrow) bool { return a.What == mechanisms.OfInk })
	air, inPen := Told{Of: mechanisms.Air, Words: "Air"}, Told{Of: mechanisms.Ink, Words: "Ink"}
	held := bare.Of(inkInThePen)
	if held != nil {
		ink = partBox(held)[boxHead]
	}
	if comes {
		for _, x := range []float64{-aside, aside} {
			of.Arrows = append(of.Arrows, mechanisms.Arrow{What: mechanisms.OfAir, Points: []outlines.Point{{x, ink + clear}, {x, foot + clear}}})
		}
		of.Arrows = append(of.Arrows, mechanisms.Arrow{What: mechanisms.OfInk, Points: []outlines.Point{{0, from}, {0, to}}})
		air, inPen = Told{mechanisms.Air, "Air: the piston takes it along.", true}, Told{mechanisms.Ink, "Ink: it follows the piston.", true}
	}
	if foot-ink > clear {
		of.Key = append(of.Key, air)
	}
	if held != nil {
		of.Key = append(of.Key, inPen)
	}
	return of
}

// partBox is the box round a part.
func partBox(p *outlines.Part) mechanisms.Box {
	return boundsOf(pointsOf([]mechanisms.Part{{Part: *p}}))
}

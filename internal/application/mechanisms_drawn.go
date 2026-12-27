package application

import (
	"cmp"
	"math"
	"slices"
	"strings"

	"remarkablepro-common/domain/outlines"

	"scribarium/internal/domain/mechanisms"
)

// Works is a stage as it is drawn: its parts from back to front in its box, over a chamber that
// is full of air wherever no part lies, if there is one. Lying is one drawn with its point to the
// left.
type Works struct {
	Parts []mechanisms.Part
	Box   mechanisms.Box
	Air   *mechanisms.Box
	Lying bool
}

// The sides of a box.
const (
	boxLeft = iota
	boxFoot
	boxRight
	boxHead
)

// smallWorks is how a mechanism that goes by stages stands on its card: at the stage, from 1,
// that shows best what it does, without what lies round the pen.
type smallWorks struct {
	stage       int
	without     []string
	near, stand bool
}

var smalls = map[string]smallWorks{
	"dip_nib":      {stage: 3, without: []string{"paper", "line on the paper"}},
	"nib_and_feed": {stage: 3, without: []string{"paper", "line of ink"}},
	"lever_filler": {stage: 4}, "piston_filler": {stage: 4}, "vacuum_filler": {stage: 5},
	"cartridge": {stage: 5}, "ratchet_pencil": {stage: 5},
	"ballpoint": {stage: 4, near: true, stand: true}, "electromagnetic_resonance": {stage: 4, stand: true},
}

// around are the parts no card shows.
var around = []string{"ink bottle", "ink in the bottle", "bubble of air"}

// small is a mechanism as its card shows it.
func (d *Desk) small(id string) Works {
	drawing, how := d.Mechanisms.Drawing(id), smalls[id]
	stage := min(max(how.stage, 1), len(drawing.Stages))
	of := Works{Lying: !how.stand}
	for _, p := range drawing.Stages[stage-1].Parts {
		if !slices.Contains(how.without, p.Name) && !slices.Contains(around, p.Name) {
			of.Parts = append(of.Parts, p)
		}
	}
	of.Box = boundsOf(pointsOf(of.Parts))
	if near, ok := drawing.Views[mechanisms.Near]; ok && how.near {
		of.Box = near
	}
	return of
}

// pointsOf are those of the outlines of some parts.
func pointsOf(of []mechanisms.Part) (out []outlines.Point) {
	for _, p := range of {
		for _, s := range p.Shapes {
			out = append(out, s.Outline...)
		}
	}
	return out
}

// boundsOf is the box round some points.
func boundsOf(of []outlines.Point) mechanisms.Box {
	out := mechanisms.Box{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
	for _, p := range of {
		out[boxLeft], out[boxRight] = min(out[boxLeft], p[0]), max(out[boxRight], p[0])
		out[boxFoot], out[boxHead] = min(out[boxFoot], p[1]), max(out[boxHead], p[1])
	}
	return out
}

// framed is the box all stages of a drawing share, so that nothing jumps from one to the next: as
// wide as the drawing says and as tall as its parts and arrows take.
func framed(d *mechanisms.Drawing) mechanisms.Box {
	const under, over = .01, .02 // left free, by the height
	var all []outlines.Point
	for _, s := range d.Stages {
		all = append(all, pointsOf(s.Parts)...)
		for _, a := range s.Arrows {
			if a.What != mechanisms.OfField {
				all = append(all, wayOf(a)...)
			}
		}
	}
	box, taken := d.Views[mechanisms.Whole], boundsOf(all)
	tall := box[boxHead] - box[boxFoot]
	box[boxFoot], box[boxHead] = max(box[boxFoot], taken[boxFoot]-under*tall), min(box[boxHead], taken[boxHead]+over*tall)
	return box
}

// wayOf are the points of an arrow. One that goes round something seen from the side is opened a
// little, so that it is seen to go round.
func wayOf(a mechanisms.Arrow) []outlines.Point {
	const flat, opened = .25, 2.4 // its height by its width; how many times as tall it becomes
	box := boundsOf(a.Points)
	if tall := box[boxHead] - box[boxFoot]; a.What != mechanisms.OfTurn || tall >= flat*(box[boxRight]-box[boxLeft]) {
		return a.Points
	}
	out := make([]outlines.Point, len(a.Points))
	for i, p := range a.Points {
		out[i] = outlines.Point{p[0], box[boxFoot] + (p[1]-box[boxFoot])*opened}
	}
	return out
}

// PartName is a part of a drawing by its name with a line to a place on it, in the units of the
// drawing. Number is 0 for the words beside an arrow, which are of no part.
type PartName struct {
	Number int
	Words  string
	Left   bool
	To     outlines.Point
	Round  mechanisms.Box // of an arrow
}

// inOneLine is a name as it is written beside a drawing.
func inOneLine(words string) string { return strings.Join(strings.Fields(words), " ") }

// numbersOf are the numbers of the parts, the same at every stage: down the left side, then down
// the right one, stage by stage.
func numbersOf(d *mechanisms.Drawing) map[string]int {
	out := map[string]int{}
	for _, s := range d.Stages {
		for _, side := range []string{mechanisms.Left, mechanisms.Right} {
			some := slices.DeleteFunc(slices.Clone(s.Labels), func(l mechanisms.Label) bool { return l.Side != side })
			slices.SortStableFunc(some, func(p, q mechanisms.Label) int { return cmp.Compare(q.To[1], p.To[1]) })
			for _, l := range some {
				if name := inOneLine(l.Words); out[name] == 0 {
					out[name] = len(out) + 1
				}
			}
		}
	}
	return out
}

// going is an arrow's word: at one stage of one mechanism, else at every stage of it, else of any.
type going struct {
	id    string
	stage int // from 1; 0 for every one
	what  mechanisms.Moving
}

var goings = map[going]string{
	{what: mechanisms.OfInk}: "ink moves", {what: mechanisms.OfAir}: "air moves", {what: mechanisms.OfPush}: "moves", {what: mechanisms.OfTurn}: "turns",
	{id: piston, what: mechanisms.OfTurn}:           "knob is turned",
	{id: piston, stage: 2, what: mechanisms.OfPush}: "piston goes down",
	{id: piston, stage: 4, what: mechanisms.OfPush}: "piston goes back",
	{id: piston, stage: 4, what: mechanisms.OfInk}:  "ink goes in",
}

func goes(id string, stage int, what mechanisms.Moving) string {
	for _, k := range []going{{id, stage, what}, {id, 0, what}, {"", 0, what}} {
		if words, ok := goings[k]; ok {
			return words
		}
	}
	return ""
}

// namesOf are the names of the parts of a stage, from 1, then a word for each sort of arrow in it
// that has one: ink and air are told apart by it (FR-032).
func namesOf(id string, d *mechanisms.Drawing, stage int, box mechanisms.Box) (out []PartName) {
	now, numbers, lefts := d.Stages[stage-1], numbersOf(d), 0
	for _, l := range now.Labels {
		name := inOneLine(l.Words)
		out = append(out, PartName{Number: numbers[name], Words: name, Left: l.Side == mechanisms.Left, To: l.To})
		if l.Side == mechanisms.Left {
			lefts++
		}
	}
	const middle = .0075 // so near the middle, by the width, an arrow is on neither side
	mid, wide, said := (box[boxLeft]+box[boxRight])/2, box[boxRight]-box[boxLeft], map[mechanisms.Moving]bool{}
	for _, a := range now.Arrows {
		words := goes(id, stage, a.What)
		if said[a.What] || words == "" {
			continue
		}
		said[a.What] = true
		way := wayOf(a)
		at := way[len(way)/2]
		if len(way) == 2 {
			at = outlines.Point{(way[0][0] + way[1][0]) / 2, (way[0][1] + way[1][1]) / 2}
		}
		aside := (at[0] - mid) / wide
		left := aside < -middle || aside <= middle && lefts < len(out)-lefts
		if left {
			lefts++
		}
		out = append(out, PartName{Words: words, Left: left, To: at, Round: boundsOf(way)})
	}
	return out
}

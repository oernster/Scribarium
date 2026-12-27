package mechanisms

import "remarkablepro-common/domain/outlines"

// Matter is what a part of a drawing is made of. A sign stands for something that is no body,
// as a line of writing.
type Matter string

// The matters.
const (
	Solid Matter = "solid"
	Ink   Matter = "ink"
	Air   Matter = "air"
	Sign  Matter = "sign"
)

// Moving is what an arrow shows. Ink and air have the word beside theirs (FR-032).
type Moving string

// What moves.
const (
	OfInk   Moving = "ink"
	OfAir   Moving = "air"
	OfPush  Moving = "push"
	OfTurn  Moving = "turn"
	OfField Moving = "field"
)

// Matters and Movings are all of them.
var (
	Matters = []Matter{Solid, Ink, Air, Sign}
	Movings = []Moving{OfInk, OfAir, OfPush, OfTurn, OfField}
)

// Part is one piece at one stage with what it is made of.
type Part struct {
	outlines.Part
	Kind Matter
}

// Arrow goes along its points and has its head at the last.
type Arrow struct {
	What   Moving
	Points []outlines.Point
}

// Label is what stands at one side of a drawing with a line to a place on it.
type Label struct {
	Words, Side string
	To          outlines.Point
}

// The sides of a drawing that a label may stand at.
const (
	Left  = "left"
	Right = "right"
)

// Stage is one of the positions a mechanism passes through, its parts from back to front.
type Stage struct {
	Name   string
	Parts  []Part
	Arrows []Arrow
	Labels []Label
}

// Bare is a stage without its arrows and labels, as the shared pages draw one.
func (s Stage) Bare() outlines.Stage {
	bare := outlines.Stage{Name: s.Name}
	for _, p := range s.Parts {
		bare.Parts = append(bare.Parts, p.Part)
	}
	return bare
}

// Box is a part of a drawing: its left, foot, right and head.
type Box [4]float64

// The views a drawing may have: all of it; for some also the part where most happens.
const (
	Whole = "whole"
	Near  = "near"
)

// Drawing is a mechanism at each of its stages. Air is a chamber that is full of it wherever no
// part lies; nil where there is none. Pass are the pairs of parts that are made to go into one
// another (NFR-GEOMETRY-001).
type Drawing struct {
	Views  map[string]Box
	Stages []Stage
	Air    *Box
	Pass   [][2]string
}

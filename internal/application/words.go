package application

import (
	"fmt"

	"scribarium/internal/domain/mechanisms"
)

// Subtitle is the line under the app's name on the front page and on About.
const Subtitle = "Explore the making of marks."

// ReadOn is the day every source was read (FR-004).
const ReadOn = "26 December 2026"

// Kinds of page (FR-002).
const (
	sourced  = "Sources"
	measured = "Measured"
	worked   = "Worked out"
	// measuredHere is of what the tablet itself measures; the other of a list of both.
	measuredHere     = "Measured here"
	workedOrMeasured = "Worked out or measured"
	// schematic is of a drawing of the app's own.
	schematic = "Schematic"
	// ofYours is of what the reader keeps of their own.
	ofYours = "Yours"
)

const (
	// notFor ends every subject's part of About these figures.
	notFor = "This is for exploring. It does not hold every important instrument. The objects are those that open collections let everybody use; how many there are of a kind or from a place says nothing about how many were made there. Scribarium is not connected with any museum nor with any maker of pens."
)

// NotKnown stands for what no source gives (FR-005); the others for a picture none is held of
// (FR-020, FR-026, FR-052, FR-062).
const (
	NotKnown     = "not known"
	NoPhotograph = "no photograph"
	NoPortrait   = "no portrait"
	// NoFamily is said of an object that belongs to none (FR-020).
	NoFamily = "In no family"
)

var names = [subjects]string{
	Collection: "Collection", Mechanisms: "Mechanisms", Timeline: "Timeline", Makers: "Makers",
	Inks: "Inks", Surfaces: "Surfaces", Science: "Science", Laboratory: "Laboratory", MyDesk: "My desk",
}

func (s Subject) String() string { return names[s] }

// under are the lines under the subjects' names on their tiles, with how many of each are built
// in: a mechanism left out of the data is left out of its line (FR-033).
func (d *Desk) under() (out [subjects]string) {
	staged := d.Mechanisms.Where(func(m *mechanisms.Mechanism) bool { return d.Mechanisms.Drawing(m.ID) != nil })
	return [subjects]string{
		Collection: fmt.Sprintf("%d objects, %d kinds", len(d.Collection.Objects.All()), len(d.Collection.Kinds.All())),
		Mechanisms: fmt.Sprintf("%d drawn, %d by stages", len(d.Mechanisms.All()), len(staged)),
		Timeline:   fmt.Sprintf("%d moments", len(d.Moments.All())),
		Makers:     fmt.Sprintf("%d people and firms", len(d.Makers.All())),
		Inks:       fmt.Sprintf("%d, soot to gel", len(d.Inks.All())),
		Surfaces:   fmt.Sprintf("%d, clay to e-paper", len(d.Surfaces.All())),
		Science:    fmt.Sprintf("%d principles", len(d.Science.All())),
		Laboratory: "eight experiments",
		MyDesk:     "your pens and inks",
	}
}

// or is words; it is others where there are none.
func or(words, others string) string {
	if words == "" {
		return others
	}
	return words
}

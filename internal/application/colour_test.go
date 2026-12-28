package application_test

import (
	"fmt"
	"strings"
	"testing"

	. "scribarium/internal/application"
	"scribarium/internal/domain/laboratory"
)

// FR-098: 10,000 L/(mol cm), 0.0001 mol/L and 1 cm let 10% through; the page says that its inputs are
// not a real ink's.
func TestTheDepthOfColour(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeExperiment(DepthOfColour)
	for i, want := range []string{"Gets through 10%", "Held back 90%", "Absorbance it adds up with depth 1", "Half is held back at a depth of 3.01 mm"} {
		same(t, "a result", d.result(i), want)
	}
	of := d.TheColour()
	same(t, "what is not told", strings.Contains(of.Ideal, "They are not those of a real ink"), true)
	same(t, "how deep", of.Deep, "1 cm of dye")
	first, last := of.Beam[0], of.Beam[len(of.Beam)-1]
	same(t, "the beam as it comes in", first, 1)
	same(t, "what leaves it", fmt.Sprintf("%.6f", last), "0.100000")
	var said []string
	for _, p := range of.Chart.Points {
		said = append(said, p.Says)
	}
	same(t, "the points", strings.Join(said, ", "), "10%, half, 1%")
	same(t, "the scale", of.Chart.Across.To, 3)
}

// FR-098: next to nothing and all but nothing are told in words, never as none or all of it; a clear
// solution holds nothing back at any depth.
func TestTheEndsOfTheColour(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		set  laboratory.ColourSet
		want string
	}{
		"dark":    {laboratory.ColourSet{Strength: 100000, Thick: 10000, Depth: 100000}, "less than 0.01%, more than 99.99%, 10000, 3.01 µm"},
		"faint":   {laboratory.ColourSet{Strength: 1000, Thick: 1, Depth: 1}, "more than 99.99%, less than 0.01%, 1 × 10⁻⁷, 3.01 m"},
		"no dye":  {laboratory.ColourSet{Strength: 10000, Thick: 0, Depth: 10000}, "100%, 0%, 0, no depth"},
		"shallow": {laboratory.ColourSet{Strength: 10000, Thick: 100, Depth: 3000}, "50.119%, 49.881%, 0.3, 3.01 mm"},
	} {
		d := labSet(LaboratoryAt{View: DepthOfColour, Colour: c.set})
		of := d.TheColour()
		var got []string
		for _, r := range of.Rows {
			got = append(got, r.Value)
		}
		same(t, name, strings.Join(got, ", "), c.want)
		same(t, "a half with no room of its own beside "+name, len(of.Chart.Points), 2)
	}
}

// FR-099: seven papers, each with its four bars; the 0 is there as any other.
func TestTheAgedPaper(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeExperiment(AgedPaper)
	of := d.TheAged()
	same(t, "the papers", len(of.Papers), len(laboratory.AgedPapers()))
	same(t, "the inks", strings.Join(of.Inks, ", "), "Bare, Ink 1, Ink 2, Ink 3")
	p := of.Papers[3]
	same(t, "the fourth", fmt.Sprint(p.Name, ", ", p.Fibre, ", ", p.Size, " ", p.Kept), "Paper 4, All bleached sulphite, size: rosin [42 0 16 17]")
	same(t, "what it does not tell", strings.Contains(of.Oven, "it does not say how many years"), true)
}

package application

import (
	"slices"

	"remarkablepro-common/application/atlas"

	"scribarium/internal/domain/laboratory"
)

// ColourPage is the experiment of light that goes through a dye (FR-098).
type ColourPage struct {
	ExperimentPage
	Light string // what stands over the beam
	// Beam is the share of the light left at equal steps through the dye, from its near side to its
	// far one; Through is the last of them as it is written.
	Beam        []float64
	Through     string
	Deep, Shows string // how deep the dye is and what the beam shows
}

// notARealInk is what the page says of its inputs.
const notARealInk = "These inputs are made up. They are not those of a real ink: no free figure for a named one was found. A dry line on paper scatters light as well, so its colour is not told here."

// leastShare is the smallest share told as a number, in percent.
const leastShare = 0.01

// percent is a share as it is written, with the rest of it beside it since next to nothing and all
// but nothing are told in words.
func percent(share, rest float64) string {
	switch {
	case share > 0 && share*hundred < leastShare:
		return "less than " + five(leastShare) + "%"
	case rest > 0 && rest*hundred < leastShare:
		return "more than " + five(hundred-leastShare) + "%"
	}
	return five(share*hundred) + "%"
}

const hundred = 100

// The units the depth is told in where half of the light is held back, for so many centimetres.
var depths = []unit{{"m", 0.01}, {"mm", 10}, {"µm", 1e4}}

// TheColour is that page.
func (d *Desk) TheColour() ColourPage {
	const steps, usual, few = 80, 1, 3 // of the beam, the usual one of depths and the digits of the half
	set := d.page.Laboratory.Colour
	dye := set.Dye()
	through := percent(dye.Through(), dye.Held())
	page := ColourPage{
		Light: "Light of one colour, in at the left", Through: through, Deep: DepthKnob.with(set.Depth) + " of dye",
		Shows: "The beam is as tall as the share of the light left in it.",
		ExperimentPage: ExperimentPage{
			Settings: d.settings(StrengthKnob, DepthKnob),
			Grounds: Grounds{
				Formulas: [][]string{{"A = ε c d", "T = 10⁻ᴬ"}},
				Letters:  "T share that gets through, A absorbance, ε strength of the dye, c concentration, d depth",
				Granted:  "One colour of light and a clear, thin solution. A share below 0.01% is given as \"less than 0.01%\".",
			},
			Ideal: notARealInk, Others: DepthOfColour.Beside(),
		},
	}
	for i := range steps + 1 {
		at := dye
		at.Depth *= laboratory.Centimetres(float64(i) / steps)
		page.Beam = append(page.Beam, at.Through())
	}
	deep, half := "no depth", 0.
	if at, is := dye.Half(); is {
		half = float64(at)
		in := fitted(half, usual, depths...)
		deep = digits(half*in.per, few) + " " + in.name
	}
	page.Rows = append(page.Rows,
		resultRow("Gets through", "", through),
		resultRow("Held back", "", percent(dye.Held(), dye.Through())),
		resultRow("Absorbance", "it adds up with depth", five(dye.Absorbance())),
		resultRow("Half is held back", "at a depth of", deep),
	)
	page.Chart = colourChart(dye, half)
	return page
}

// colourChart is how much gets through against the depth, with the depth at which half of it does
// where that has room of its own beside the reader's.
func colourChart(dye laboratory.Dye, half float64) Chart {
	const across, up, times, twice, clear = 6, 4, 3, 2, 0.1 // the steps of the scales; the scale across holds so many depths
	at := func(cm float64) laboratory.Dye {
		of := dye
		of.Depth = laboratory.Centimetres(cm)
		return of
	}
	share := func(cm float64) float64 { return at(cm).Through() * hundred }
	depth := float64(dye.Depth)
	most := atlas.Reaching(times*depth, across)
	chart := Chart{
		Title: "Light that gets through, against depth in cm", Short: "Light through, against depth in cm", Across: scaled(0, most, across), Up: scaled(0, hundred, up),
		Curve:  curved(0, most, Doubt{}, share),
		Points: []ChartPoint{{At: [2]float64{depth, share(depth)}, Says: percent(dye.Through(), dye.Held())}},
	}
	for i := range chart.Up.Marks {
		chart.Up.Marks[i].Label += "%"
	}
	double := twice * depth
	far := func(cm float64) bool { return max(cm-half, half-cm) > clear*most }
	if half > clear*most/twice && half < most && far(depth) && far(double) {
		chart.Points = append(chart.Points, ChartPoint{At: [2]float64{half, share(half)}, Says: "half"})
	}
	chart.Points = append(chart.Points, ChartPoint{At: [2]float64{double, share(double)}, Says: percent(at(double).Through(), at(double).Held())})
	return chart
}

// AgedPage is what ink did to paper that was aged (FR-099): measured, not worked out.
type AgedPage struct {
	Title, Order, Ordered string   // Ordered is Order where there is little room
	Inks                  []string // what each bar of a paper is of, the bare one first
	Papers                []AgedBars
	Up                    Scale
	InksTold              []string
	Quote                 string
	Oven, OvenShort       string // what the figures do not tell
	Terms                 string
	Others                []LaboratoryView
}

// AgedBars are the bars of a paper, in percent, with what it is made of.
type AgedBars struct {
	Name, Fibre, Size string
	Kept              []int
}

// TheAged is that page.
func (d *Desk) TheAged() AgedPage {
	const quarters = 4
	page := AgedPage{
		Title: "Folding strength kept after 72 hours at 100 °C, in percent", Order: "always in this order", Ordered: "in this order",
		Inks: []string{"Bare", "Ink 1", "Ink 2", "Ink 3"}, Up: scaled(0, hundred, quarters),
		InksTold: []string{
			"Ink 1: the standard writing ink of the United States government, an iron gall ink.",
			"Ink 2: the same with sulphuric acid in place of hydrochloric.",
			"Ink 3: as ink 2 with gum arabic.",
		},
		Quote:     "“The effect on papers suitable for permanent records, which deteriorated very little when uninked, was more apparent than on papers of lower grade.”",
		Oven:      "The heat of an oven stands for age here; it does not say how many years. Bare paper 7 was tested six times and kept 61 to 77, so small differences say little.",
		OvenShort: "An oven is not years on a shelf. Bare paper 7, tested six times, kept 61 to 77.",
		Terms:     "Sulphite is wood pulp. Size is what is added so that ink does not spread in the paper.",
		Others:    AgedPaper.Beside(),
	}
	for i, p := range laboratory.AgedPapers() {
		page.Papers = append(page.Papers, AgedBars{Name: "Paper " + five(float64(i+1)), Fibre: p.Fibre, Size: "size: " + p.Size, Kept: slices.Clone(p.Kept[:])})
	}
	return page
}

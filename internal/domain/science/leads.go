package science

import (
	"strings"

	"remarkablepro-common/domain/figures"
)

// Pencils is the group of the figures of pencil leads. The others are named as they are asked
// for: these make a chart (FR-065).
const Pencils = "pencil"

const (
	hardness = "hardness"
	leadOf   = "pencil lead " // stands before the grade
)

// Lead is a pencil lead by its grade with its hardness: as its source writes it and as a number
// of the same unit.
type Lead struct {
	Grade string
	*Value
	Hardness float64
	// Astray says that it is softer than the lead before it, whose grade is the softer.
	Astray bool
}

// Leads are the leads whose hardness was measured, by grade from the softest. A figure that is
// no number is left out; the data's own test finds one.
func (l *List) Leads() (out []Lead) {
	for _, v := range l.Figures(Pencils) {
		n, err := figures.Parse(v.Value)
		if v.Quantity != hardness || err != nil {
			continue
		}
		of := Lead{Grade: strings.TrimPrefix(v.Of, leadOf), Value: v, Hardness: n.Float()}
		of.Astray = len(out) > 0 && of.Hardness < out[len(out)-1].Hardness
		out = append(out, of)
	}
	return out
}

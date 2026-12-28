package laboratory

import "math"

// The units a dye is measured in, which its formula takes as they are.
type (
	LitresPerMoleCentimetre float64
	MolesPerLitre           float64
	Centimetres             float64
)

// Dye is a clear, thin solution with light of one colour going through it (FR-098).
type Dye struct {
	Strength LitresPerMoleCentimetre
	Thick    MolesPerLitre
	Depth    Centimetres
}

// Absorbance is ε c d.
func (d Dye) Absorbance() float64 {
	return float64(d.Strength) * float64(d.Thick) * float64(d.Depth)
}

// Through is the share of the light that gets through, 10^-A, which is never none; Held is the rest
// of it, exact where next to nothing is held back too.
func (d Dye) Through() float64 {
	return max(math.Exp(-math.Ln10*d.Absorbance()), math.SmallestNonzeroFloat64)
}

func (d Dye) Held() float64 { return -math.Expm1(-math.Ln10 * d.Absorbance()) }

// Half is the depth at which half of the light is held back; false where the dye holds none.
func (d Dye) Half() (Centimetres, bool) {
	each := float64(d.Strength) * float64(d.Thick)
	if each == 0 {
		return 0, false
	}
	return Centimetres(math.Log10(2) / each), true
}

// The dials of the dye. The name of each has the step it counts in.
var (
	StrengthLitres      = Dial{0, 10000, 100000, 1}
	ThickMicromoles     = Dial{0, 100, 10000, 1e6}
	DepthTenThousandths = Dial{1, 10000, 100000, 1e4} // of a centimetre
)

// ColourSet is the settings of the dye, each in the steps of its dial.
type ColourSet struct{ Strength, Thick, Depth int }

// FirstColour is that of the first start.
var FirstColour = ColourSet{StrengthLitres.First, ThickMicromoles.First, DepthTenThousandths.First}

// Holds says that every setting is within its limits.
func (s ColourSet) Holds() bool {
	return StrengthLitres.Has(s.Strength) && ThickMicromoles.Has(s.Thick) && DepthTenThousandths.Has(s.Depth)
}

// Dye is what the settings describe.
func (s ColourSet) Dye() Dye {
	return Dye{
		Strength: LitresPerMoleCentimetre(StrengthLitres.SI(s.Strength)), Thick: MolesPerLitre(ThickMicromoles.SI(s.Thick)),
		Depth: Centimetres(DepthTenThousandths.SI(s.Depth)),
	}
}

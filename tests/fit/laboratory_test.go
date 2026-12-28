package fit

import (
	"strings"
	"testing"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"scribarium/internal/application"
)

// labKnobs are the first and the last knob of each experiment.
var labKnobs = map[application.LaboratoryView][2]application.Knob{
	application.CapillaryRise: {application.TubeKnob, application.GravityKnob},
	application.ChannelFlow:   {application.ChannelKnob, application.ViscosityKnob},
	application.StripBending:  {application.StripKnob, application.ForceKnob},
	application.InkSoaking:    {application.PoreKnob, application.SoakThickKnob},
	application.PressureDrag:  {application.PushKnob, application.FrictionKnob},
	application.DepthOfColour: {application.StrengthKnob, application.DepthKnob},
}

// labTaps is more than any setting has steps to its limit.
const labTaps = 150

// experiment draws the one showing and answers the common part of its page.
func (r rig) experiment() (application.ExperimentPage, atlas.Drawn) {
	switch r.Page().Laboratory.View {
	case application.CapillaryRise:
		of := r.TheCapillary()
		return of.ExperimentPage, r.p.Capillary(r.Head(), of)
	case application.ChannelFlow:
		of := r.TheFlow()
		return of.ExperimentPage, r.p.Flow(r.Head(), of)
	case application.InkSoaking:
		of := r.TheSoaking()
		r.Letters(of.Says, of.Says+strings.Join(of.Refusal.Says, ""))
		return of.ExperimentPage, r.p.Soaking(r.Head(), of)
	case application.PressureDrag:
		of := r.ThePressing()
		return of.ExperimentPage, r.p.Pressing(r.Head(), of)
	case application.DepthOfColour:
		of := r.TheColour()
		r.Letters(of.Light, of.Light+of.Shows+of.Deep+of.Through)
		return of.ExperimentPage, r.p.Colour(r.Head(), of)
	default:
		of := r.TheBending()
		return of.ExperimentPage, r.p.Bending(r.Head(), of)
	}
}

// tried holds the page of an experiment, as it is set now, to its places.
func (r rig) tried() {
	r.Helper()
	of, d := r.experiment()
	name := ""
	for _, s := range of.Settings {
		name += s.Value + ", "
		r.Letters(s.Label, s.Label+s.Value+s.Under)
	}
	for _, row := range of.Rows {
		r.Letters(name, row.Label+row.Note+row.Value)
	}
	for _, line := range of.Grounds.Formulas {
		for _, l := range strings.Join(line, "") {
			if !r.Fonts.Has(l, canvas.Sans) {
				r.Errorf("%s: the font has no %q", name, l)
			}
		}
	}
	r.Letters(name, strings.ReplaceAll(of.Grounds.Letters, "ℓ", "")+of.Grounds.Granted+of.Warning.Words+of.Ideal+of.Chart.Title+of.Chart.Short)
	r.Fits(name, d)
}

// FR-070: the page of the experiments holds its words.
func TestLaboratoryFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Laboratory)
		r.Fits("laboratory", r.p.Laboratory(r.Head(), r.TheLaboratory()))
	})
}

// FR-071, FR-072: each experiment holds its words at every step of every setting, the rest as
// they start.
func TestEveryStepFits(t *testing.T) {
	views := len(labKnobs)
	parted(t, views, func(r rig, part int) {
		v := application.CapillaryRise + application.LaboratoryView(part)
		r.SeeExperiment(v)
		for k := labKnobs[v][0]; k <= labKnobs[v][1]; k++ {
			for _, way := range []int{-1, 1} {
				r.ResetExperiment()
				for before := r.Page(); ; before = r.Page() {
					r.tried()
					if r.Change(k, way); r.Page() == before {
						break
					}
				}
			}
		}
	})
}

// FR-072: each experiment holds its words with every setting at either limit or as it starts.
func TestEveryLimitFits(t *testing.T) {
	const ways, parts = 3, 4
	parted(t, parts, func(r rig, part int) {
		for v, knobs := range labKnobs {
			all := 1
			for range knobs[1] - knobs[0] + 1 {
				all *= ways
			}
			r.SeeExperiment(v)
			for i := range all {
				if i%parts != part {
					continue
				}
				r.ResetExperiment()
				for k, left := knobs[0], i; k <= knobs[1]; k, left = k+1, left/ways {
					for range labTaps * min(left%ways, 1) {
						r.Change(k, 2*(left%ways)-ways)
					}
				}
				r.tried()
			}
		}
	})
}

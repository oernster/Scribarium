package application

import (
	"fmt"
	"slices"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"

	"scribarium/internal/domain/laboratory"
)

// LaboratoryView is a page of this subject. What is kept has its number, so a new one goes at
// the end.
type LaboratoryView int

const (
	AllExperiments LaboratoryView = iota
	CapillaryRise
	ChannelFlow
	StripBending
	InkSoaking
	PressureDrag
	DepthOfColour
	AgedPaper
	PenTrace
	laboratoryViews
)

// LaboratoryAt is where the reader is among the experiments, with the settings of each.
type LaboratoryAt struct {
	View     LaboratoryView
	Rise     laboratory.RiseSet
	Flow     laboratory.FlowSet
	Bending  laboratory.BendingSet
	Soaking  laboratory.SoakingSet
	Pressing laboratory.PressingSet
	Colour   laboratory.ColourSet
}

// experiment is what is said of one wherever it is named. Asks is the question it answers; also
// are other names it is found by; from and to are the first and the last of its knobs, which one
// that is measured has none of. Basis is the word for its figures where they are not worked out.
type experiment struct {
	name, title, asks string
	also              []string
	credit, basis     string
	from, to          Knob
}

var experiments = [laboratoryViews]experiment{
	CapillaryRise: {
		name: "Capillary rise", title: "Capillary rise", asks: "How high does a liquid climb in a narrow tube?", also: []string{"Tube"},
		credit: "Formula: Wikipedia, Jurin's law and Capillary length, CC BY-SA 4.0. Water at 20 °C: IAPWS.", from: TubeKnob, to: GravityKnob,
	},
	ChannelFlow: {
		name: "Flow", title: "Flow in a channel", asks: "How much liquid does a narrow channel let through?", also: []string{"Channel"},
		credit: "Formula: Wikipedia, Hagen-Poiseuille equation and Reynolds number, CC BY-SA 4.0.", from: ChannelKnob, to: ViscosityKnob,
	},
	StripBending: {
		name: "Bending", title: "Bending", asks: "How far does a pressed strip bend?", also: []string{"Strip"},
		credit: "Formula: Wikipedia (Deflection, Second moment of area, Euler-Bernoulli beam theory), CC BY-SA 4.0.", from: StripKnob, to: ForceKnob,
	},
	InkSoaking: {
		name: "Ink soaking", title: "Ink soaking", asks: "How far does a liquid soak along paper?", also: []string{"Pore", "Washburn"},
		credit: "Formula: Wikipedia, Washburn's equation, CC BY-SA 4.0. Copy paper: Materials 13, 2754, CC BY 4.0.", from: PoreKnob, to: SoakThickKnob,
	},
	PressureDrag: {
		name: "Pressure and drag", title: "Pressure and drag", asks: "How hard does a point press on the paper?", also: []string{"Friction"},
		credit: "Formula: Wikipedia, Pressure and Friction, CC BY-SA 4.0.", from: PushKnob, to: FrictionKnob,
	},
	DepthOfColour: {
		name: "Depth of colour", title: "Depth of colour", asks: "How much light gets through a dye?", also: []string{"Dye", "Absorbance", "Beer-Lambert"},
		credit: "Formula: Wikipedia, Beer-Lambert law and Transmittance, CC BY-SA 4.0.", from: StrengthKnob, to: DepthKnob,
	},
	AgedPaper: {
		name: "Aged paper", title: "Aged paper", asks: "What does ink do to paper as it ages?", also: []string{"Folding strength"},
		credit: "Republished courtesy of the National Institute of Standards and Technology. RP779, 1935.", basis: measured, from: Knobs,
	},
	PenTrace: {
		name: "Trace of a pen", title: "Trace of a pen", asks: "How long, how fast and how hard did you write?", also: []string{"Handwriting", "Speed of a pen"},
		credit: "Measured on this tablet by its own marker. Formula: Wikipedia, Speed, CC BY-SA 4.0.", basis: measuredHere, from: Knobs,
	},
}

// inOrder is how the experiments stand on the page the subject opens on, a liquid's first,
// those that are measured last.
var inOrder = []LaboratoryView{CapillaryRise, InkSoaking, ChannelFlow, StripBending, PressureDrag, DepthOfColour, AgedPaper, PenTrace}

// Name is what the buttons to an experiment call it.
func (v LaboratoryView) Name() string { return experiments[v].name }

// Beside are the experiments before v and after it, the last beside the first.
func (v LaboratoryView) Beside() []LaboratoryView {
	at, all := slices.Index(inOrder, v), len(inOrder)
	return []LaboratoryView{inOrder[(at+all-1)%all], inOrder[(at+1)%all]}
}

// laboratoryTopic is the desk as this subject uses it.
type laboratoryTopic struct{ ofSubject }

func (t laboratoryTopic) at() LaboratoryView { return t.page.Laboratory.View }

func (t laboratoryTopic) Heading() string {
	if t.at() == AllExperiments {
		return t.of.String()
	}
	return experiments[t.at()].title
}

func (t laboratoryTopic) Basis() string {
	if t.at() == AllExperiments {
		return workedOrMeasured
	}
	return or(experiments[t.at()].basis, worked)
}

func (t laboratoryTopic) Credits() string {
	if t.at() == AllExperiments {
		return "Drawn for Scribarium. Each experiment's page names the sources of its formula and figures."
	}
	return experiments[t.at()].credit
}

func (t laboratoryTopic) Mend(p *Page) {
	p.Laboratory = p.Laboratory.mended()
	if at := &p.Laboratory; at.View < 0 || at.View >= laboratoryViews {
		at.View = AllExperiments
	}
}

func (t laboratoryTopic) Enter() { t.page.Laboratory.View = AllExperiments }
func (t laboratoryTopic) Lead()  { t.Enter() }

// Called tells one kept experiment from another by the settings that were changed.
func (t laboratoryTopic) Called() string {
	of := experiments[t.at()]
	if t.at() == AllExperiments {
		return t.of.String()
	}
	if of.from > of.to {
		return of.name
	}
	if with := t.page.Laboratory.changed(of.from, of.to); with != "" {
		return of.name + ": " + with
	}
	return of.name + ", as it starts"
}

// Entries are the experiments, each with the settings it was left with.
func (t laboratoryTopic) Entries() (out []atlas.Findable[Page]) {
	for _, v := range inOrder {
		out = append(out, atlas.Findable[Page]{
			Name: v.Name(), Under: t.of.String(), Also: append([]string{experiments[v].title}, experiments[v].also...),
			Page: Page{Subject: Laboratory, Laboratory: LaboratoryAt{View: v}},
		})
	}
	return out
}

// The articles the formulas are from, each as it was read.
var formulasFrom = []cited.Words{
	{From: cited.Source{Name: cited.FromWiki + "Jurin's law", Revision: 1390531134}}, {From: cited.Source{Name: cited.FromWiki + "Capillary length", Revision: 1390530492}},
	{From: cited.Source{Name: cited.FromWiki + "Hagen-Poiseuille equation", Revision: 1375932864}}, {From: cited.Source{Name: cited.FromWiki + "Reynolds number", Revision: 1392477450}},
	{From: cited.Source{Name: cited.FromWiki + "Deflection (engineering)", Revision: 1315389755}}, {From: cited.Source{Name: cited.FromWiki + "Second moment of area", Revision: 1342166681}},
	{From: cited.Source{Name: cited.FromWiki + "Euler-Bernoulli beam theory", Revision: 1385426116}},
	{From: cited.Source{Name: cited.FromWiki + "Washburn's equation", Revision: 1390551379}}, {From: cited.Source{Name: cited.FromWiki + "Pressure", Revision: 1393008146}},
	{From: cited.Source{Name: cited.FromWiki + "Friction", Revision: 1390799154}},
	{From: cited.Source{Name: "Materials 13, 2754", Address: "https://www.mdpi.com/1996-1944/13/12/2754", Licence: "CC BY 4.0"}},
	{From: cited.Source{Name: cited.FromWiki + "Beer-Lambert law", Revision: 1392571181}}, {From: cited.Source{Name: cited.FromWiki + "Transmittance", Revision: 1387297475}},
	{From: cited.Source{Name: cited.FromWiki + "Speed", Revision: 1391639062}},
	{From: cited.Source{Name: "National Bureau of Standards: Research Paper 779", Address: "https://nvlpubs.nist.gov/nistpubs/jres/14/jresv14n4p463_A1b.pdf", Licence: "Republished courtesy of the National Institute of Standards and Technology"}},
}

func (t laboratoryTopic) Behind() (heading string, words []string) {
	return t.of.String(), append([]string{
		"Every result but those of aged paper is worked out on the tablet by the formula its page shows. The formulas were tried against values worked out apart from this app. A result has five digits at most; what is taken for granted stands under each formula.",
		fmt.Sprintf("The tube starts with water at 20 °C: a surface tension of %s and a density of %s. That density is the water's own, with nothing taken off for the air.",
			TensionKnob.with(laboratory.FirstRise.Tension), DensityKnob.with(laboratory.FirstRise.Heavier)),
		"What aged paper kept of its strength is a printed table of 1935, as it was measured then. The trace of a pen is measured by the marker while its page shows; nothing of it is kept unless you ask.",
		"Everything was read on 26 December 2026.",
	}, credits.Sources(append(formulasFrom[:len(formulasFrom):len(formulasFrom)], t.water()...))...)
}

// ExperimentCard is an experiment on the page the subject opens on (FR-070).
type ExperimentCard struct {
	View       LaboratoryView
	Name, Asks string
}

// LaboratoryPage is that page.
type LaboratoryPage struct{ Cards []ExperimentCard }

// TheLaboratory is that page.
func (d *Desk) TheLaboratory() (page LaboratoryPage) {
	for _, v := range inOrder {
		page.Cards = append(page.Cards, ExperimentCard{View: v, Name: v.Name(), Asks: experiments[v].asks})
	}
	return page
}

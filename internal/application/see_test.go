package application_test

import (
	"testing"

	"remarkablepro-common/application/atlas"

	. "scribarium/internal/application"
)

// FR-021, FR-026, FR-031, FR-042, FR-051, FR-055, FR-060, FR-064: each thing has its page, which
// stands in its own subject; what was left elsewhere stays.
func TestTheWaysFromOneToAnother(t *testing.T) {
	t.Parallel()
	d := opened()
	for what, c := range map[string]struct {
		see  func()
		want func(p *Page)
	}{
		"an object":   {func() { d.SeeObject("a") }, func(p *Page) { p.Subject, p.Collection = Collection, CollectionAt{View: OneObject, Object: "a"} }},
		"a kind":      {func() { d.SeeKind("a") }, func(p *Page) { p.Subject, p.Collection = Collection, CollectionAt{View: OneKind, Kind: "a"} }},
		"a family":    {func() { d.SeeFamily("a") }, func(p *Page) { p.Subject, p.Collection = Collection, CollectionAt{View: OneFamily, Family: "a"} }},
		"a mechanism": {func() { d.SeeMechanism("a") }, func(p *Page) { p.Subject, p.Mechanisms = Mechanisms, MechanismsAt{View: OneMechanism, Mechanism: "a"} }},
		"a moment": {func() { d.SeeMoment("a") }, func(p *Page) {
			p.Subject, p.Timeline = Timeline, TimelineAt{View: OneMoment, TimesAt: atlas.TimesAt{Moment: "a"}}
		}},
		"a maker":       {func() { d.SeeMaker("a") }, func(p *Page) { p.Subject, p.Makers = Makers, MakersAt{View: OneMaker, Maker: "a"} }},
		"an ink":        {func() { d.SeeInk("a") }, func(p *Page) { p.Subject, p.Inks = Inks, InksAt{View: OneInk, Ink: "a"} }},
		"a surface":     {func() { d.SeeSurface("a") }, func(p *Page) { p.Subject, p.Surfaces = Surfaces, SurfacesAt{View: OneSurface, Surface: "a"} }},
		"a principle":   {func() { d.SeePrinciple("a") }, func(p *Page) { p.Subject, p.Science = Science, ScienceAt{View: OnePrinciple, Principle: "a"} }},
		"the leads":     {func() { d.SeePencilGrades() }, func(p *Page) { p.Subject, p.Science = Science, ScienceAt{View: PencilGrades} }},
		"an experiment": {func() { d.SeeExperiment(ChannelFlow) }, func(p *Page) { p.Subject, p.Laboratory.View = Laboratory, ChannelFlow }},
	} {
		d = opened()
		want := d.Page()
		c.want(&want)
		c.see()
		same(t, what, d.Page(), want)
	}
	for i, id := range []string{"rise", "flow", "bending"} {
		v, ok := Experiment(id)
		same(t, "a page for "+id, ok && v == CapillaryRise+LaboratoryView(i), true)
	}
	for _, p := range d.Science.All() {
		_, ok := Experiment(p.Experiment)
		same(t, "what "+p.ID+" leads to", ok, p.Experiment != "")
	}
}

// FR-009: a page kept or found changes where the reader is in its own subject and nothing that it
// does not show: the settings of the other experiments stay.
func TestWhatStaysWithAnotherPage(t *testing.T) {
	t.Parallel()
	mine := Page{Collection: CollectionAt{Family: "f", Kind: "k", Object: "o", Beside: [MostBeside]string{"b"}}}
	other := Page{
		Collection: CollectionAt{Family: "F", Kind: "K", Object: "O", Beside: [MostBeside]string{"B"}, Place: 1},
		Mechanisms: MechanismsAt{Mechanism: "M"}, Timeline: TimelineAt{TimesAt: atlas.TimesAt{Moment: "M"}}, Makers: MakersAt{Maker: "M"}, Inks: InksAt{Ink: "I"}, Surfaces: SurfacesAt{Surface: "S"}, Science: ScienceAt{Principle: "P"},
	}
	other.Laboratory.Rise.Radius, other.Laboratory.Flow.Radius, other.Laboratory.Bending.Length = 1, 2, 3
	for v, change := range map[CollectionView]func(*CollectionAt){
		Families: func(*CollectionAt) {}, OneFamily: func(at *CollectionAt) { at.Family = "F" }, OneKind: func(at *CollectionAt) { at.Kind = "K" }, OneObject: func(at *CollectionAt) { at.Object = "O" },
		SideBySide: func(at *CollectionAt) { at.Beside, at.Place = [MostBeside]string{"B"}, 1 },
	} {
		from, want := other.At(Collection), mine.At(Collection)
		from.Collection.View, want.Collection.View = v, v
		change(&want.Collection)
		same(t, "a page of the collection", mine.With(from), want)
	}
	for v, change := range map[LaboratoryView]func(*LaboratoryAt){
		AllExperiments: func(*LaboratoryAt) {}, CapillaryRise: func(at *LaboratoryAt) { at.Rise.Radius = 1 },
		ChannelFlow: func(at *LaboratoryAt) { at.Flow.Radius = 2 }, StripBending: func(at *LaboratoryAt) { at.Bending.Length = 3 },
	} {
		from, want := other.At(Laboratory), mine.At(Laboratory)
		from.Laboratory.View, want.Laboratory.View = v, v
		change(&want.Laboratory)
		same(t, "an experiment", mine.With(from), want)
	}
	for s, change := range map[Subject]func(*Page){
		Mechanisms: func(p *Page) { p.Mechanisms = other.Mechanisms }, Timeline: func(p *Page) { p.Timeline = other.Timeline }, Makers: func(p *Page) { p.Makers = other.Makers },
		Inks: func(p *Page) { p.Inks = other.Inks }, Surfaces: func(p *Page) { p.Surfaces = other.Surfaces }, Science: func(p *Page) { p.Science = other.Science },
	} {
		want := mine.At(s)
		change(&want)
		same(t, s.String(), mine.With(other.At(s)), want)
	}
}

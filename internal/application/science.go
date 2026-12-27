package application

import (
	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"

	"scribarium/internal/domain/science"
)

// ScienceView is a page of this subject. What is kept has its number, so a new one goes at the
// end.
type ScienceView int

const (
	AllPrinciples ScienceView = iota
	OnePrinciple
	PencilGrades // the measured leads by their grades (FR-065)
	scienceViews
)

// ScienceAt is where the reader is in the science. Principle is the ID of the one last looked at.
type ScienceAt struct {
	View      ScienceView
	Principle string
}

// scienceTopic is the desk as this subject uses it.
type scienceTopic struct{ ofSubject }

// Basis is that of the page showing: the leads were measured, the rest is drawn.
func (t scienceTopic) Basis() string {
	if t.page.Science.View == PencilGrades {
		return measured
	}
	return schematic
}

func (t scienceTopic) Heading() string {
	switch t.page.Science.View {
	case OnePrinciple:
		return t.principle().Title
	case PencilGrades:
		return leadsTitle
	}
	return t.of.String()
}

func (t scienceTopic) Called() string { return t.Heading() }

func (t scienceTopic) Credits() string {
	switch t.page.Science.View {
	case OnePrinciple:
		return principleCredit(t.principle())
	case PencilGrades:
		return leadsCredit
	}
	return "Drawn for Scribarium. Each principle's page names the sources of its words."
}

func (t scienceTopic) Reading() string {
	if t.page.Science.View == OnePrinciple {
		return t.principle().Article
	}
	return ""
}

func (t scienceTopic) Mend(p *Page) {
	at := &p.Science
	if at.View < 0 || at.View >= scienceViews || at.View == OnePrinciple && t.Desk.Science.One(at.Principle) == nil {
		at.View = AllPrinciples
	}
}

func (t scienceTopic) Enter() { t.page.Science.View = AllPrinciples }
func (t scienceTopic) Lead()  { t.Enter() }

// Step goes round the principles. The chart of the leads stands among them where the hardness of
// pencils does.
func (t scienceTopic) Step(n int) {
	switch t.page.Science.View {
	case OnePrinciple:
		t.SeePrinciple(t.Desk.Science.Beside(t.page.Science.Principle, n))
	case PencilGrades:
		t.SeePrinciple(t.Desk.Science.Beside(ofPencils, n))
	}
}

func (t scienceTopic) Matter() (atlas.Thing, bool) {
	if t.page.Science.View != OnePrinciple {
		return atlas.Thing{}, false
	}
	p := t.principle()
	return atlas.Thing{Key: "principle/" + p.ID, Name: p.Title, Sort: "Principle"}, true
}

// Entries are the principles with the chart of the leads, which is found by every grade.
func (t scienceTopic) Entries() (out []atlas.Findable[Page]) {
	for _, p := range t.Desk.Science.All() {
		out = append(out, atlas.Findable[Page]{
			Name: p.Title, Under: t.of.String() + ": " + p.Group.String(), Also: t.articleOf(&p),
			Page: Page{Subject: Science, Science: ScienceAt{View: OnePrinciple, Principle: p.ID}},
		})
	}
	also := []string{"Grades of pencils", "Hardness of pencil leads"}
	for _, l := range t.Desk.Science.Leads() {
		also = append(also, l.Grade)
	}
	return append(out, atlas.Findable[Page]{
		Name: leadsTitle, Under: t.of.String() + ": a chart", Also: also, Page: Page{Subject: Science, Science: ScienceAt{View: PencilGrades}},
	})
}

// articleOf is the name of a principle's article where it is about nothing else here, as Jurin's
// law; none where it tells of an instrument as well.
func (t scienceTopic) articleOf(p *science.Principle) []string {
	same := t.Desk.Science.Where(func(o *science.Principle) bool { return o.Article == p.Article })
	if p.Article == "" || p.Article == p.Title || len(same) > 1 {
		return nil
	}
	return []string{p.Article}
}

func (t scienceTopic) Behind() (heading string, words []string) {
	var of []cited.Words
	for _, p := range t.Desk.Science.All() {
		of = append(of, p.Words...)
		if p.Formula != nil {
			of = append(of, cited.Words{From: p.Formula.From})
		}
	}
	for _, l := range t.Desk.Science.Leads() {
		of = append(of, cited.Words{From: l.From})
	}
	return t.of.String(), append([]string{
		"Each drawing explains; none is to scale. The words are whole sentences of the sources named here. The letters of a formula are explained in our own words.",
		"The three heights beside the page on how high a liquid climbs are worked out on the tablet by the formula there.",
		"The hardness of the pencil leads is as one paper measured it. " + unlikeGrades + " " + unreviewed + " " + oneMaker,
		"Everything was read on 26 December 2026.",
	}, credits.Sources(append(of, t.water()...))...)
}

// water is where the figures of it that the experiments start with are from.
func (d *Desk) water() (of []cited.Words) {
	for _, v := range d.Science.Values.All() {
		if v.Of == "water" && (v.Group == "surface-tension" || v.Group == "density") {
			of = append(of, cited.Words{From: v.From})
		}
	}
	return of
}

// principle is the one showing.
func (d *Desk) principle() *science.Principle { return d.Science.One(d.page.Science.Principle) }

// SeePrincipleAt shows the principle in place i of them all.
func (d *Desk) SeePrincipleAt(i int) { d.SeePrinciple(d.Science.All()[i].ID) }

// TryIt goes to the experiment of the principle showing; it is a button only where there is one.
func (d *Desk) TryIt() {
	if v, ok := Experiment(d.principle().Experiment); ok {
		d.SeeExperiment(v)
	}
}

// waysFromPrinciple are the other principles, the mechanisms and the inks that one leads to; what
// is not built in is left out (FR-033).
func (d *Desk) waysFromPrinciple(p *science.Principle) (out atlas.Ways) {
	for _, id := range p.Near {
		if o := d.Science.One(id); o != nil {
			out = append(out, atlas.Way{Name: o.Title, See: func() { d.SeePrinciple(id) }})
		}
	}
	for _, id := range p.Mechanisms {
		if m := d.Mechanisms.One(id); m != nil {
			out = append(out, atlas.Way{Name: m.Name, See: func() { d.SeeMechanism(id) }})
		}
	}
	for _, id := range p.Inks {
		if i := d.Inks.One(id); i != nil {
			out = append(out, atlas.Way{Name: i.Title, See: func() { d.SeeInk(id) }})
		}
	}
	return out
}

// FollowPrinciple goes where way i of the principle showing leads.
func (d *Desk) FollowPrinciple(i int) { d.waysFromPrinciple(d.principle())[i].See() }

package application

import (
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"

	"scribarium/internal/domain/science"
)

// ofPencils is the ID of the principle the chart of the leads belongs to.
const ofPencils = "pencil-hardness"

// What is said round the chart (FR-065).
const (
	leadsTitle   = "Pencil leads by grade"
	leadsCredit  = "Figures: V. Bertin, The physics of pencil drawing, 2026, CC BY 4.0. Words: " + credits.Wikipedia + "."
	unlikeGrades = "The grades of two makers need not agree."
	unreviewed   = "The paper was not reviewed by others before it came out."
	oneMaker     = "Pencils of one maker were measured. The spread of the figures: " + NotKnown + "."
)

// LeadBar is a measured lead: its grade, its hardness as the source writes it and as a number to
// draw. Says is what its grade is among them, empty for one between the ends.
type LeadBar struct {
	Grade, Says, Value string
	Hardness           float64
}

// LeadsPage is the chart of the leads by their grades.
type LeadsPage struct {
	Title, Note string // over the chart
	Scale       Scale
	Bars        []LeadBar
	// Astray is the place of a lead that is softer than the one before it, with AstraySays of the
	// two; 0 for none.
	Astray     int
	AstraySays string
	Told       string
	Care       string // over the lines that follow
	Cares      []string
	Ways       []string // what it leads to
}

// TheLeads is that page.
func (d *Desk) TheLeads() LeadsPage {
	const steps = 6
	leads := d.Science.Leads()
	page := LeadsPage{
		Title: "How hard the lead is, in MPa", Note: "a longer bar is a harder lead",
		Care: "Read these figures with care", Cares: []string{unlikeGrades, unreviewed, oneMaker},
		Ways: d.waysFromLeads().Names(),
	}
	most := 0.0
	for i, l := range leads {
		page.Bars = append(page.Bars, LeadBar{Grade: l.Grade, Value: l.Value.Value, Hardness: l.Hardness})
		most = max(most, l.Hardness)
		if l.Astray && page.Astray == 0 {
			page.Astray = i
			page.AstraySays = "Here " + l.Grade + " is softer than " + leads[i-1].Grade + ", against the order of the grades."
		}
	}
	if n := len(page.Bars); n > 1 {
		page.Bars[0].Says, page.Bars[n-1].Says = "softest grade", "hardest grade"
	}
	page.Scale = scaled(0, atlas.Reaching(most, steps), steps)
	if p := d.Science.One(ofPencils); p != nil {
		for _, w := range p.Words {
			page.Told = strings.TrimSpace(page.Told + " " + strings.Join(w.Sentences, " "))
		}
	}
	return page
}

// waysFromLeads are the principle of the chart and the mechanisms that show it.
func (d *Desk) waysFromLeads() atlas.Ways {
	p := d.Science.One(ofPencils)
	if p == nil {
		return nil
	}
	return append(atlas.Ways{{Name: p.Title, See: func() { d.SeePrinciple(p.ID) }}}, d.waysFromPrinciple(&science.Principle{Mechanisms: p.Mechanisms})...)
}

// FollowLeads goes where way i of the chart leads.
func (d *Desk) FollowLeads(i int) { d.waysFromLeads()[i].See() }

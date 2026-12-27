package application

import (
	"strings"

	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"

	"scribarium/internal/domain/laboratory"
	"scribarium/internal/domain/science"
)

// PrincipleCell is a principle in the list. At is its place among all of them.
type PrincipleCell struct {
	At        int
	ID, Title string
}

// PrincipleGroup is those about one thing under its name (FR-063).
type PrincipleGroup struct {
	Name  string
	Cells []PrincipleCell
}

// SciencePage is the page the subject opens on: the groups, some on each page of the list. Chosen
// is the page of the principle last looked at.
type SciencePage struct {
	Pages  [][]PrincipleGroup
	Chosen int
}

// scienceLists are the groups of each page of the list.
var scienceLists = [][]science.Group{{science.Flows, science.Bends}, {science.Dries, science.Light, science.Sensed}}

// TheScience is that page.
func (d *Desk) TheScience() (page SciencePage) {
	for i, groups := range scienceLists {
		var on []PrincipleGroup
		for _, g := range groups {
			of := PrincipleGroup{Name: g.String()}
			for _, p := range d.Science.Of(g) {
				of.Cells = append(of.Cells, PrincipleCell{At: d.Science.Place(p.ID), ID: p.ID, Title: p.Title})
				if p.ID == d.page.Science.Principle {
					page.Chosen = i
				}
			}
			on = append(on, of)
		}
		page.Pages = append(page.Pages, on)
	}
	return page
}

// FormulaTold is a formula as it is drawn, Up over Down after Left; one with nothing under it
// stands on the line. Letters are what each letter in it is.
type FormulaTold struct {
	Left, Up, Down string
	Letters        []science.Letter
}

// formulaTold cuts a formula where it is divided. A root stays on the line, since what it is of
// ends in it.
func formulaTold(f *science.Formula) *FormulaTold {
	left, right, _ := strings.Cut(f.Text, "= ")
	of := &FormulaTold{Left: left + "=", Up: right, Letters: f.Letters}
	if up, down, ok := strings.Cut(right, " / "); ok && !strings.Contains(right, "√") {
		of.Up, of.Down = up, strings.TrimSuffix(strings.TrimPrefix(down, "("), ")")
	}
	return of
}

// ClimbCase is a height worked out for an angle.
type ClimbCase struct{ Angle, Height string }

// ClimbTold is what the page of how high a liquid climbs has of its own: some heights worked out
// by its formula.
type ClimbTold struct {
	Heading string
	Cases   []ClimbCase
	NotAPen string
}

// climbing is the ID of that principle. Its words begin with a sentence of another one, which
// says what drives the liquid.
const (
	climbing     = "capillary-rise"
	drivenBy     = "capillarity"
	drivenWith   = "diameter of the tube"
	climbHeading = "Worked out: water at 20 °C in a tube of 0.1 mm radius"
	notAPen      = "An ideal tube is not a pen: this does not tell how much a pen writes."
)

// climbAngles are those the heights are worked out for, in degrees.
var climbAngles = []int{0, 60, 100}

func climbTold() *ClimbTold {
	of := &ClimbTold{Heading: climbHeading, NotAPen: notAPen}
	for _, angle := range climbAngles {
		set := laboratory.FirstRise
		set.Angle = angle
		high, way := set.Tube().Rise(), "up"
		if high < 0 {
			high, way = -high, "down"
		}
		of.Cases = append(of.Cases, ClimbCase{"θ = " + inDegrees(angle), inMillimetres(high) + " " + way})
	}
	return of
}

// PrinciplePage is one principle (FR-064).
type PrinciplePage struct {
	ID      string       // what its drawing is known by
	Told    []string     // the sentences of one source after those of another
	Formula *FormulaTold // nil for one that has none
	Climb   *ClimbTold   // nil for all but one
	Also    []string     // what it leads to
	Try     string       // the button to its experiment; empty for none
	Article bool         // there is one to read
}

// ThePrinciple is that page.
func (d *Desk) ThePrinciple() PrinciplePage {
	p := d.principle()
	page := PrinciplePage{ID: p.ID, Also: d.waysFromPrinciple(p).Names(), Article: p.Article != ""}
	for _, w := range p.Words {
		page.Told = append(page.Told, strings.Join(w.Sentences, " "))
	}
	if p.Formula != nil {
		page.Formula = formulaTold(p.Formula)
	}
	if p.ID == climbing {
		page.Climb = climbTold()
		if first := d.sentenceOf(drivenBy, drivenWith); first != "" {
			page.Told = []string{first + " " + strings.Join(page.Told, " ")}
		}
	}
	if v, ok := Experiment(p.Experiment); ok {
		page.Try = "Try " + strings.ToLower(experiments[v].name)
	}
	return page
}

// sentenceOf is a principle's sentence with a part in it; empty where there is none.
func (d *Desk) sentenceOf(id, part string) string {
	if p := d.Science.One(id); p != nil {
		for _, w := range p.Words {
			for _, s := range w.Sentences {
				if strings.Contains(s, part) {
					return s
				}
			}
		}
	}
	return ""
}

func principleCredit(p *science.Principle) string {
	of, what := p.Words, "Words"
	if p.Formula != nil {
		of, what = append(of[:len(of):len(of)], cited.Words{From: p.Formula.From}), "Words and formula"
	}
	water := ""
	if p.ID == climbing {
		water = " Water's figures: IAPWS."
	}
	return what + ": " + credits.Line(of) + "." + water + " Drawn for Scribarium."
}

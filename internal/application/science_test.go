package application_test

import (
	"fmt"
	"strings"
	"testing"

	. "scribarium/internal/application"
	"scribarium/internal/domain/science"
)

// FR-063: at least 30 principles in five groups, each in one; the list opens on the page of the
// one last looked at.
func TestTheScience(t *testing.T) {
	t.Parallel()
	const least = 30
	d := opened()
	seen, names := map[string]int{}, []string{}
	for _, page := range d.TheScience().Pages {
		for _, g := range page {
			names = append(names, g.Name)
			for _, c := range g.Cells {
				seen[c.ID]++
				d.SeePrincipleAt(c.At)
				same(t, "what the cell opens", d.Head().Title, c.Title)
			}
		}
	}
	same(t, "the groups", strings.Join(names, "; "), "How a liquid climbs and flows; How a point bends and rubs; How a mark dries and stays; What light does to it; How a pen is sensed")
	same(t, "enough of them", len(seen) >= least, true)
	for _, p := range d.Science.All() {
		same(t, p.Title, seen[p.ID], 1)
	}
	d.SeePrinciple("emr")
	d.First()
	same(t, "back on the list", d.Page().Science.View, AllPrinciples)
	same(t, "the page of the last one", d.TheScience().Chosen, 1)
}

// FR-064, FR-003, FR-012: the page of a principle has whole sentences, its formula with each
// letter explained, its article and where it is from.
func TestAPrinciple(t *testing.T) {
	t.Parallel()
	d := opened()
	for i, p := range d.Science.All() {
		d.SeePrincipleAt(i)
		of, h := d.ThePrinciple(), d.Head()
		same(t, p.Title+"'s kind", h.Kind, "Schematic")
		same(t, "its credit", strings.HasPrefix(h.Credit, "Words") && strings.HasSuffix(h.Credit, "Drawn for Scribarium."), true)
		same(t, "its drawing", of.ID, p.ID)
		same(t, "its article", d.Article(), p.Article)
		same(t, "a way to it", of.Article, p.Article != "")
		told := strings.Join(of.Told, " ")
		for _, w := range p.Words {
			for _, s := range w.Sentences {
				same(t, "it has "+s, strings.Contains(told, s), true)
			}
		}
		same(t, "it has a formula", of.Formula != nil, p.Formula != nil)
		if of.Formula != nil {
			same(t, "its letters", len(of.Formula.Letters), len(p.Formula.Letters))
		}
	}
	d.SeePrinciple("stiffness")
	f := d.ThePrinciple().Formula
	same(t, "a formula over a line", f.Left+" "+f.Up+" over "+f.Down, "d = F L³ over 3 E I")
	d.SeePrinciple("wicking")
	f = d.ThePrinciple().Formula
	same(t, "a root stays whole", f.Up+f.Down, "√(γ r t cos θ / (2 μ))")
}

// FR-064: how high a liquid climbs leads to its experiment, says what drives the liquid and works
// out three heights; the others have none of that.
func TestHowHighALiquidClimbs(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeePrinciple("capillary-rise")
	of := d.ThePrinciple()
	same(t, "the heights", fmt.Sprint(of.Climb.Cases), "[{θ = 0° 148.62 mm up} {θ = 60° 74.308 mm up} {θ = 100° 25.807 mm down}]")
	same(t, "the first sentence", strings.HasPrefix(of.Told[0], "If the diameter of the tube is sufficiently small"), true)
	same(t, "its credit", d.Head().Credit, "Words and formula: Wikipedia, CC BY-SA 4.0. Water's figures: IAPWS. Drawn for Scribarium.")
	same(t, "the button", of.Try, "Try capillary rise")
	d.TryIt()
	same(t, "the experiment", d.Page().Laboratory.View, CapillaryRise)
	d.SeePrinciple("wetting")
	same(t, "heights elsewhere", d.ThePrinciple().Climb == nil, true)
	d.SeePrinciple("ball")
	same(t, "a button to no experiment", d.ThePrinciple().Try, "")
	d.TryIt()
	same(t, "still there", d.Page().Subject, Science)
}

// FR-064, FR-033: a principle leads to others, to mechanisms and to inks; what is not built in is
// left out.
func TestWhereAPrincipleLeads(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeePrinciple("viscosity")
	same(t, "the ways", strings.Join(d.ThePrinciple().Also, "; "), "Smooth flow; Ballpoint; Ballpoint ink")
	for i, s := range []Subject{Science, Mechanisms, Inks} {
		d.SeePrinciple("viscosity")
		d.FollowPrinciple(i)
		same(t, "where it leads", d.Page().Subject, s)
	}
	none := []string{"none"}
	d.Science = science.New([]science.Principle{{ID: "alone", Near: none, Mechanisms: none, Inks: none}, {ID: "capillary-rise"}}, nil)
	d.SeePrinciple("alone")
	same(t, "ways to nothing", len(d.ThePrinciple().Also), 0)
	d.SeePrinciple("capillary-rise")
	same(t, "no sentence to begin with", len(d.ThePrinciple().Told), 0)
}

// FR-012: the arrows go round the principles; from the leads they go to those beside the hardness
// of pencils.
func TestBesideAPrinciple(t *testing.T) {
	t.Parallel()
	d := opened()
	all := d.Science.All()
	d.SeePrincipleAt(0)
	d.Move(-1)
	same(t, "before the first", d.Page().Science.Principle, all[len(all)-1].ID)
	d.Move(1)
	same(t, "after the last", d.Page().Science.Principle, all[0].ID)
	d.SeePencilGrades()
	d.Move(-1)
	same(t, "before the leads", d.Page().Science.Principle, "pencil-mark")
}

// FR-013, FR-015: a principle is found by its name and by its article's, the leads by a grade, an
// experiment by its names.
func TestFindingTheScience(t *testing.T) {
	t.Parallel()
	d := opened()
	for typed, title := range map[string]string{
		"Jurin": "How high a liquid climbs", "Viscosity": "Viscosity", "4H": "Pencil leads by grade", "Flow in a channel": "Flow in a channel", "Strip": "Bending",
	} {
		seen := false
		for _, r := range d.Find(typed).Rows {
			d.Look(r.At)
			seen = seen || d.Head().Title == title
		}
		same(t, typed+" finds "+title, seen, true)
	}
}

// FR-016: a principle has notes; the list, the leads and the experiments have none.
func TestNotesOfTheScience(t *testing.T) {
	t.Parallel()
	d := opened()
	for what, c := range map[string]struct {
		see  func()
		want bool
	}{
		"the list": {func() { d.Show(Science) }, false}, "the leads": {d.SeePencilGrades, false}, "a principle": {func() { d.SeePrinciple("yield") }, true},
		"the experiments": {func() { d.Show(Laboratory) }, false}, "an experiment": {func() { d.SeeExperiment(StripBending) }, false},
	} {
		c.see()
		same(t, what, d.NotesLabel() != "", c.want)
	}
}

// FR-065: the leads in the order of their grades with what the chart must say of them.
func TestTheLeads(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeePencilGrades()
	same(t, "its title", d.Head().Title, "Pencil leads by grade")
	same(t, "its credit", strings.Contains(d.Head().Credit, "The physics of pencil drawing"), true)
	of := d.TheLeads()
	var bars []string
	for _, b := range of.Bars {
		bars = append(bars, strings.TrimSpace(b.Grade+" "+b.Value+" "+b.Says))
	}
	same(t, "the bars", strings.Join(bars, "; "), "6B 50 softest grade; 4B 117; 2B 332; B 262; HB 600; 2H 884; 4H 1,100 hardest grade")
	same(t, "the end of the scale", of.Scale.To, 1200)
	same(t, "the one astray", of.Bars[of.Astray].Grade+": "+of.AstraySays, "B: Here B is softer than 2B, against the order of the grades.")
	same(t, "what to mind", strings.Join(of.Cares, " "), "The grades of two makers need not agree. The paper was not reviewed by others before it came out. Pencils of one maker were measured. The spread of the figures: not known.")
	same(t, "its first way", of.Ways[0], "Pencil hardness")
	d.FollowLeads(0)
	same(t, "where it leads", d.Page().Science.Principle, "pencil-hardness")
	d.Science = science.New(nil, nil)
	of = d.TheLeads()
	same(t, "with no leads", len(of.Bars)+len(of.Ways), 0)
}

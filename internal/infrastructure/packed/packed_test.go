package packed

import (
	"encoding/hex"
	"errors"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"scribarium/internal/domain/mechanisms"
	"scribarium/internal/domain/moments"
)

// load is what is built in.
func load(t *testing.T) All {
	t.Helper()
	all, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	return all
}

// FR-020, FR-030, FR-040, FR-050, FR-055, FR-060, FR-063: what is built in reads and holds
// together; whatever is said to be photographed is.
func TestWhatIsBuiltIn(t *testing.T) {
	t.Parallel()
	all := load(t)
	for what, c := range map[string]struct{ got, want int }{
		"families": {len(all.Collection.Families.All()), 13}, "kinds": {len(all.Collection.Kinds.All()), 81}, "objects": {len(all.Collection.Objects.All()), 158},
		"moments": {len(all.Moments.All()), 118}, "people": {len(all.Makers.People()), 30}, "firms": {len(all.Makers.Firms()), 10},
		"inks": {len(all.Inks.All()), 24}, "surfaces": {len(all.Surfaces.All()), 20}, "principles": {len(all.Science.All()), 35},
	} {
		if c.got != c.want {
			t.Errorf("%d %s, not %d", c.got, what, c.want)
		}
	}
	photographed := func(key string, there bool) {
		for _, small := range []bool{true, false} {
			if _, err := Picture(key, small); there && err != nil {
				t.Errorf("%s: %v", key, err)
			}
		}
	}
	for _, o := range all.Collection.Objects.All() {
		photographed(o.ID, o.Picture != nil)
	}
	for _, k := range all.Collection.Kinds.All() {
		photographed(OfAKind+k.ID, k.Picture != nil)
	}
	for _, i := range all.Inks.All() {
		photographed(OfAnInk+i.ID, i.Picture != nil)
	}
	for _, s := range all.Surfaces.All() {
		photographed(OfASurface+s.ID, s.Picture != nil)
	}
	for _, m := range all.Makers.All() {
		photographed(OfAPerson+m.ID, m.Portrait != nil)
		photographed(OfAMakersOwn+m.ID, m.Picture != nil)
	}
	for _, m := range all.Moments.All() {
		photographed(OfAMoment+m.ID, m.Picture != nil)
	}
	if _, err := Picture("none", true); err == nil {
		t.Error("a photograph of nothing")
	}
}

// folder is a whole set of empty lists with one file in the place of its own.
func folder(name, body string) fstest.MapFS {
	in := fstest.MapFS{}
	for _, f := range Lists {
		in[f] = &fstest.MapFile{Data: []byte("[]")}
	}
	in[name] = &fstest.MapFile{Data: []byte(body)}
	return in
}

// Files that are missing, no data or name what is not there are refused.
func TestBadDataIsRefused(t *testing.T) {
	t.Parallel()
	if _, err := Read(folder(MomentsFile, `[{"ID": "a", "Region": "Europe", "Sort": "made"}]`)); err != nil {
		t.Errorf("good data: %v", err)
	}
	stage := folder(MechanismsFile, `[{"ID": "lever", "Drawn": [{}], "Steps": [{"Stages": [2]}]}]`)
	stage[Geometry+"/lever.json"] = &fstest.MapFile{Data: []byte(`{"Stages": [{}]}`)}
	for what, in := range map[string]fstest.MapFS{
		"no files": {}, "a country that is on no map": folder(ObjectsFile, `[{"ID": "o", "Country": "XX"}]`), "no data": folder(ObjectsFile, "{"), "a family": folder(KindsFile, `[{"ID": "a", "Family": "b"}]`), "no family": folder(KindsFile, `[{"ID": "a"}]`),
		"a sort of event": folder(MomentsFile, `[{"ID": "a", "Region": "Europe", "Sort": "dreamt"}]`), "no sort": folder(MomentsFile, `[{"ID": "a", "Region": "Europe"}]`),
		"a kind": folder(SurfacesFile, `[{"ID": "a", "Wrote": [{"Kind": "b"}]}]`), "an ink": folder(PrinciplesFile, `[{"ID": "a", "Inks": ["b"]}]`),
		"a figure": folder(InksFile, `[{"ID": "a", "Measured": ["b"]}]`), "an experiment": folder(PrinciplesFile, `[{"ID": "a", "Experiment": "b"}]`),
		"a group": folder(MechanismsFile, `[{"ID": "a", "Group": 9}]`), "a sort of maker": folder(MakersFile, `[{"ID": "a", "Is": "robot"}]`),
		"no drawing": folder(MechanismsFile, `[{"ID": "a", "Drawn": [{}]}]`), "no such stage": stage, "a stage of a still": folder(MechanismsFile, `[{"ID": "a", "Steps": [{"Stages": [1]}]}]`),
		"a still of nothing": folder(StillsFile, `[{"ID": "a"}]`),
	} {
		if _, err := Read(in); !errors.Is(err, ErrData) {
			t.Errorf("%s: answered %v", what, err)
		}
	}
}

// FR-033: a mechanism drawn once that is not among the stills is left out with whatever leads
// to it; one that is stays.
func TestAStillThatIsNotListedIsLeftOut(t *testing.T) {
	t.Parallel()
	in := folder(MechanismsFile, `[{"ID": "quill"}, {"ID": "reed"}]`)
	for name, body := range map[string]string{
		StillsFile: `[{"ID": "reed"}]`, FamiliesFile: `[{"ID": "f"}]`, KindsFile: `[{"ID": "k", "Family": "f", "Mechanisms": ["quill", "reed"]}]`,
		MakersFile: `[{"ID": "m", "Is": "firm", "Filed": "M", "Crafts": ["pens"], "Countries": ["France"], "Mechanisms": ["quill"]}]`, PrinciplesFile: `[{"ID": "p", "Mechanisms": ["reed", "quill"]}]`,
	} {
		in[name] = &fstest.MapFile{Data: []byte(body)}
	}
	all, err := Read(in)
	if err != nil {
		t.Fatal(err)
	}
	if got := all.Mechanisms.All(); len(got) != 1 || got[0].ID != "reed" {
		t.Errorf("the mechanisms are %v", got)
	}
	reed := []string{"reed"}
	if k, m, p := all.Collection.Kinds.One("k").Mechanisms, all.Makers.One("m").Mechanisms, all.Science.One("p").Mechanisms; !slices.Equal(k, reed) || len(m) != 0 || !slices.Equal(p, reed) {
		t.Errorf("the ways to them are %v, %v and %v", k, m, p)
	}
}

// FR-030, FR-032, FR-033: nine are set out by stages, each with what a page of it needs; every
// other is on the list of stills.
func TestTheDrawings(t *testing.T) {
	t.Parallel()
	all, staged := load(t), 0
	for _, m := range all.Mechanisms.All() {
		d := all.Mechanisms.Drawing(m.ID)
		if d == nil {
			continue
		}
		staged++
		if _, ok := d.Views[mechanisms.Whole]; !ok || len(d.Stages) < 2 {
			t.Errorf("%s has %d stages in %v", m.ID, len(d.Stages), d.Views)
		}
		for _, s := range d.Stages {
			if s.Name == "" || len(s.Parts) == 0 || len(s.Labels) == 0 {
				t.Errorf("%s: stage %q has %d parts and %d labels", m.ID, s.Name, len(s.Parts), len(s.Labels))
			}
			for _, p := range s.Parts {
				if raw, err := hex.DecodeString(p.Colour); !slices.Contains(mechanisms.Matters, p.Kind) || err != nil || p.Colour != "" && len(raw) != 3 {
					t.Errorf("%s: %s is %q in %q", m.ID, p.Name, p.Kind, p.Colour)
				}
			}
			for _, a := range s.Arrows {
				if !slices.Contains(mechanisms.Movings, a.What) || len(a.Points) < 2 {
					t.Errorf("%s: an arrow shows %q through %d points", m.ID, a.What, len(a.Points))
				}
			}
			for _, l := range s.Labels {
				if l.Side != mechanisms.Left && l.Side != mechanisms.Right || l.Words == "" {
					t.Errorf("%s: %q stands at %q", m.ID, l.Words, l.Side)
				}
			}
		}
	}
	if staged != 9 {
		t.Errorf("%d are set out by stages", staged)
	}
}

// FR-032: the piston filler draws ink in as its piston goes away from the nib, which is at the
// foot of the drawing.
func TestThePistonGoesUpAsTheInkComesIn(t *testing.T) {
	t.Parallel()
	d := load(t).Mechanisms.Drawing("piston_filler")
	foot := func(s mechanisms.Stage) (low float64) {
		low = 1000
		for _, p := range s.Parts {
			if strings.HasPrefix(p.Name, "piston") {
				for _, shape := range p.Shapes {
					for _, at := range shape.Outline {
						low = min(low, at[1])
					}
				}
			}
		}
		return low
	}
	drawn := 0
	for i := 1; i < len(d.Stages); i++ {
		in := slices.ContainsFunc(d.Stages[i].Arrows, func(a mechanisms.Arrow) bool {
			return a.What == mechanisms.OfInk && a.Points[len(a.Points)-1][1] > a.Points[0][1]
		})
		if in {
			drawn++
			if foot(d.Stages[i]) < foot(d.Stages[i-1]) {
				t.Errorf("at stage %d ink comes in and the piston is at %v, from %v", i+1, foot(d.Stages[i]), foot(d.Stages[i-1]))
			}
		}
	}
	if drawn == 0 {
		t.Error("no stage draws ink in")
	}
}

// FR-040, FR-043, FR-044: the moments stand by date; each sort of event has one; two dates are
// two; a patent asked for is told apart from one given.
func TestTheMoments(t *testing.T) {
	t.Parallel()
	all := load(t).Moments
	seen, other, last := map[string]bool{}, 0, -10000
	for _, m := range all.All() {
		if m.Year < last || m.Date == "" {
			t.Errorf("%s is of %q in %d, after %d", m.ID, m.Date, m.Year, last)
		}
		last, seen[m.Sort] = m.Year, true
		if m.Other != nil {
			other++
			if m.Other.Date == "" || m.Other.Date == m.Date || len(m.Other.Words.Sentences) != 1 || !strings.Contains(m.Other.Words.Sentences[0], strings.Fields(m.Other.Date)[0]) {
				t.Errorf("%s: the other date is %q in %v", m.ID, m.Other.Date, m.Other.Words.Sentences)
			}
		}
	}
	for _, s := range moments.Sorts {
		if !seen[s] {
			t.Errorf("nothing was %s", s)
		}
	}
	if other == 0 {
		t.Error("no moment has two dates")
	}
	for id, want := range map[string]string{"biro-patents-in-britain": "patent filed", "loud-patents-a-rolling-ball-pen": "patent granted"} {
		if m := all.One(id); m == nil || m.Sort != want {
			t.Errorf("%s is %v", id, m)
		}
	}
}

// FR-065: every lead whose hardness was measured is on the chart; B is softer than its 2B.
func TestTheLeads(t *testing.T) {
	t.Parallel()
	leads := load(t).Science.Leads()
	var astray []string
	for _, l := range leads {
		if l.Unit != "MPa" {
			t.Errorf("%s is in %q", l.Grade, l.Unit)
		}
		if l.Astray {
			astray = append(astray, l.Grade)
		}
	}
	if len(leads) != 7 || !slices.Equal(astray, []string{"B"}) {
		t.Errorf("%d leads, against the order %v", len(leads), astray)
	}
}

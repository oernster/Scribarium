package application_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"
	commonkit "remarkablepro-common/testkit"

	. "scribarium/internal/application"
	"scribarium/internal/domain/laboratory"
	"scribarium/testkit"
)

type desk struct {
	*Desk
	own  *testkit.Own
	kept *commonkit.Kept[atlas.State[Page]]
	log  *commonkit.Log
	// books are the notebooks of what the pages show.
	books *commonkit.Notebooks[string]
}

// opened is the desk over what is built in, with pages kept from before.
func opened(marks ...Page) desk {
	d := desk{own: testkit.NewOwn(), kept: &commonkit.Kept[atlas.State[Page]]{State: atlas.State[Page]{Bookmarks: marks}}, log: &commonkit.Log{}, books: &commonkit.Notebooks[string]{}}
	d.Desk = Open(testkit.Sources(), d.own.Kept(), d.kept, d.books, d.log)
	return d
}

func same[T comparable](t *testing.T, what string, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("%s: %v, not %v", what, got, want)
	}
}

// FR-001: nine subjects, each opened by its own tile, in the order of the drawings, with the
// lines the drawings have.
func TestTheSubjects(t *testing.T) {
	t.Parallel()
	d := opened()
	of := d.TheFront()
	var said []string
	for i, s := range Subjects {
		d.ShowTile(i)
		same(t, "what the tile opens", d.Page().Subject, s)
		same(t, "its title", d.Head().Title, s.String())
		said = append(said, s.String()+": "+of.Under[i])
	}
	// A still that is left out (FR-033) lowers how many mechanisms are drawn.
	drawn := len(d.Mechanisms.All())
	same(t, "the tiles", strings.Join(said, "; "), fmt.Sprintf("Collection: 158 objects, 81 kinds; Mechanisms: %d drawn, 9 by stages; Timeline: 118 moments; Makers: 427 people and firms; Inks: 24, soot to gel; Surfaces: 20, clay to e-paper; Science: 35 principles; Laboratory: eight experiments; My desk: your pens and inks", drawn))
}

// FR-009: every start shows the front page, with the settings every experiment starts with.
func TestOpensOnTheFrontPage(t *testing.T) {
	t.Parallel()
	d := opened(Page{Subject: Timeline})
	same(t, "the first page", d.Page().Subject, Front)
	same(t, "nothing stands round it", d.Head(), atlas.Head{})
	same(t, "a tube of 0.1 mm", d.Page().Laboratory, LaboratoryAt{Rise: laboratory.FirstRise, Flow: laboratory.FirstFlow, Bending: laboratory.FirstBending, Soaking: laboratory.FirstSoaking, Pressing: laboratory.FirstPressing, Colour: laboratory.FirstColour})
	d.Show(Collection)
	d.Contents()
	same(t, "back on it", d.Page().Subject, Front)
}

// FR-002, FR-003, FR-012: each subject's page has the word for what stands behind it and says
// where its figures are from; it has no article and none stands beside it.
func TestEachSubjectsPage(t *testing.T) {
	t.Parallel()
	d := opened()
	for s, kind := range map[Subject]string{Collection: "Sources", Mechanisms: "Schematic", Timeline: "Sources", Makers: "Sources", Inks: "Sources", Surfaces: "Sources", Science: "Schematic", Laboratory: "Worked out or measured", MyDesk: "Yours"} {
		d.Show(s)
		same(t, s.String(), d.Head().Kind, kind)
		same(t, "its credit is said", d.Head().Credit != "", true)
		same(t, s.String()+"'s article", d.Article(), "")
		before := d.Page()
		d.Move(1)
		same(t, "after the arrow", d.Page(), before)
		same(t, "a page leads to it", d.Inner(), false)
	}
	d.SeePencilGrades()
	same(t, "the leads", d.Head().Kind, "Measured")
}

// FR-004: each subject has a part of About these figures, which says what the app is not for;
// the front page has them all.
func TestAboutTheseFigures(t *testing.T) {
	t.Parallel()
	d := opened()
	const least = 3 // its heading, its words and what it is not for
	all := len(d.Figures().Body)
	for _, s := range Subjects {
		d.Show(s)
		of := d.Figures().Body
		same(t, "it says something", len(of) >= least, true)
		all -= len(of)
		same(t, "its heading", of[0].Text, s.String())
		last := of[len(of)-1].Text
		same(t, "what it is not for", strings.HasPrefix(last, "This is for exploring.") && strings.Contains(last, "nor with any maker of pens"), true)
	}
	same(t, "what the front page has over them", all, 0)
}

// FR-006, FR-072: a kept experiment has its settings; one that is past a limit has those of the
// first start.
func TestAKeptExperiment(t *testing.T) {
	t.Parallel()
	first := opened().Page().Laboratory
	good := first
	good.View, good.Rise.Radius = CapillaryRise, 5
	d := opened(Page{Subject: Laboratory, Laboratory: good})
	d.Return(0)
	same(t, "the narrowest tube", d.Page().Laboratory.Rise.Radius, 5)
	for what, spoil := range map[string]func(*LaboratoryAt){
		"a radius of 0":        func(at *LaboratoryAt) { at.Rise.Radius = 0 },
		"no liquid":            func(at *LaboratoryAt) { at.Flow.Viscosity = 0 },
		"a strip of no length": func(at *LaboratoryAt) { at.Bending.Length = 0 },
	} {
		for v := CapillaryRise; v <= StripBending; v++ {
			at := first
			spoil(&at)
			at.View = v
			d := opened(Page{Subject: Laboratory, Laboratory: at})
			d.Return(0)
			at = d.Page().Laboratory
			at.View = first.View
			same(t, what, at, first)
		}
	}
}

// FR-006: a page of every subject is kept, listed the latest first and shown again.
func TestBookmarks(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, s := range Subjects {
		d.Show(s)
		same(t, "keeping", d.Keep(), atlas.NoteKept)
	}
	after := opened(d.kept.State.Bookmarks...)
	rows, _ := after.Bookmarks()
	for i, s := range Subjects {
		at := len(Subjects) - 1 - i
		same(t, "its name", rows[at].Name, s.String())
		after.Return(at)
		same(t, "the page kept", after.Page().Subject, s)
	}
}

// FR-006: a bookmark of what is no longer there and one of a page there never was show the page
// their subject opens on; one of what is there shows it.
func TestABookmarkOfNothing(t *testing.T) {
	t.Parallel()
	const far = 99
	view := func(p Page) int {
		return int(p.Collection.View) + int(p.Mechanisms.View) + int(p.Timeline.View) + int(p.Makers.View) + int(p.Inks.View) + int(p.Surfaces.View) + int(p.Science.View) + int(p.Laboratory.View)
	}
	for _, p := range []Page{
		{Subject: Collection, Collection: CollectionAt{View: far}}, {Subject: Collection, Collection: CollectionAt{View: OneFamily, Family: "none"}},
		{Subject: Collection, Collection: CollectionAt{View: OneKind, Kind: "none"}}, {Subject: Collection, Collection: CollectionAt{View: OneObject, Object: "none"}},
		{Subject: Mechanisms, Mechanisms: MechanismsAt{View: -1}}, {Subject: Mechanisms, Mechanisms: MechanismsAt{View: OneMechanism, Mechanism: "none"}},
		{Subject: Timeline, Timeline: TimelineAt{View: far}}, {Subject: Timeline, Timeline: TimelineAt{View: OneMoment, TimesAt: atlas.TimesAt{Moment: "none"}}},
		{Subject: Makers, Makers: MakersAt{View: far}}, {Subject: Makers, Makers: MakersAt{View: OneMaker, Maker: "none"}},
		{Subject: Inks, Inks: InksAt{View: far}}, {Subject: Inks, Inks: InksAt{View: OneInk, Ink: "none"}},
		{Subject: Surfaces, Surfaces: SurfacesAt{View: far}}, {Subject: Surfaces, Surfaces: SurfacesAt{View: OneSurface, Surface: "none"}},
		{Subject: Science, Science: ScienceAt{View: far}}, {Subject: Science, Science: ScienceAt{View: OnePrinciple, Principle: "none"}},
		{Subject: Laboratory, Laboratory: LaboratoryAt{View: far}},
	} {
		d := opened(p)
		d.Return(0)
		same(t, "its subject", d.Page().Subject, p.Subject)
		same(t, "its view", view(d.Page()), 0)
	}
	for _, stage := range []int{-1, 0, 2, far} {
		d := opened(Page{Subject: Mechanisms, Mechanisms: MechanismsAt{View: OneMechanism, Mechanism: "piston_filler", Stage: stage}})
		d.Return(0)
		want := MechanismsAt{View: OneMechanism, Mechanism: "piston_filler"}
		if stage == 2 {
			want.Stage = stage
		}
		same(t, "a stage", d.Page().Mechanisms, want)
	}
}

// FR-007: a bookmark that cannot be saved is said to be.
func TestABookmarkThatCannotBeSaved(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Timeline)
	d.kept.Err = errors.New("the disk is full")
	same(t, "keeping", d.Keep(), atlas.NoteNotKept)
	same(t, "the log", d.log.Says("the disk is full"), true)
}

// FR-015: what is not found is said and stays as it was entered.
func TestNothingFound(t *testing.T) {
	t.Parallel()
	found := opened().Find("zzz")
	same(t, "what was entered", found.Typed, "zzz")
	same(t, "said", found.None != "", true)
}

// Package app is the app's own pages as the shared run loop shows them: which
// frame is drawn for what the desk is on and what a tap on one of them does.
package app

import (
	"image"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"

	"scribarium/internal/application"
	"scribarium/internal/ui/layout"
	"scribarium/internal/ui/paint"
)

// InternalFault titles the screen that says the app itself failed.
const InternalFault = "Scribarium hit a problem"

// Painter draws the app's frames in one layout.
type Painter interface {
	loop.Painter
	Geometry() layout.Geometry

	Front(of application.FrontPage) atlas.Drawn
	collectionPainter
	objectPainter
	mechanismsPainter
	timelinePainter
	makersPainter
	inksPainter
	surfacesPainter
	sciencePainter
	laboratoryPainter
	deskPainter
}

// Deps are the collaborators the composition root hands over.
type Deps struct {
	loop.Tablet
	Desk     *application.Desk
	Painters loop.Painters[Painter]
}

// view is what is showing with all it needs to be drawn again as it was left: the page of a list
// with what each subject keeps of its own, beside its pages.
type view struct {
	page   int
	turned bool // to that page; false on coming to a list
	object objectView
}

// pages are the app's own.
type pages struct {
	desk     *application.Desk
	painters loop.Painters[Painter]
	view     view
	alters   bool // whether a box written in changed something else on its page
	leaves   bool // whether the page showing was left for another screen
}

// New builds the run loop, opening on the front page (FR-009).
func New(d Deps) *loop.Loop {
	return loop.New(d.Tablet, loop.Atlas{
		Fault: InternalFault, Desk: d.Desk, Pages: &pages{desk: d.Desk, painters: d.Painters},
		Painter: func(l surface.Layout) loop.Painter { return d.Painters.For(l) },
	})
}

// Turn goes to a page of the list showing; Leave back to the desk's own page.
func (a *pages) Turn(page int) { a.view.page, a.view.turned = page, true }
func (a *pages) Leave()        { a.view, a.leaves = view{}, true }

// Page is what is showing, drawn; says is what came of asking for its article.
func (a *pages) Page(l surface.Layout, says string) atlas.Drawn {
	p := a.painters.For(l)
	switch a.desk.Page().Subject {
	case application.Collection:
		if a.desk.OnAnObject() {
			return a.object(p, says)
		}
		return a.collection(p, says)
	case application.Mechanisms:
		return a.mechanisms(p, says)
	case application.Timeline:
		return a.timeline(p, says)
	case application.Makers:
		return a.makers(p, says)
	case application.Inks:
		return a.inks(p, says)
	case application.Surfaces:
		return a.surfaces(p, says)
	case application.Science:
		return a.science(p, says)
	case application.Laboratory:
		return a.laboratory(p, says)
	case application.MyDesk:
		return a.myDesk(p, says)
	}
	return p.Front(a.desk.TheFront())
}

// Tap answers a tap on a page of a subject.
func (a *pages) Tap(l surface.Layout, s atlas.Spot, at image.Point) {
	p := a.painters.For(l)
	switch s.Act.Block() {
	case paint.CollectionActs:
		a.collectionTap(p, s, at)
	case paint.ObjectActs:
		a.objectTap(p, s, at)
	case paint.MechanismsActs:
		a.mechanismsTap(p, s, at)
	case paint.TimelineActs:
		a.timelineTap(p, s)
	case paint.MakersActs:
		a.makersTap(p, s, at)
	case paint.InksActs:
		a.inksTap(s)
	case paint.SurfacesActs:
		a.surfacesTap(s)
	case paint.ScienceActs:
		a.scienceTap(p, s, at)
	case paint.LaboratoryActs:
		a.laboratoryTap(p, s, at)
	case paint.MyDeskActs:
		a.myDeskTap(p, s, at)
	case paint.SeeDay:
		a.desk.SeeObject(a.desk.TheFront().Day.ID)
	}
}

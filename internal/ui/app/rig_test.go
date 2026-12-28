package app

import (
	"slices"
	"testing"

	worded "remarkablepro-common/application/atlas"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"
	"remarkablepro-common/ui/screens"

	"scribarium/internal/application"
	"scribarium/internal/ui/layout"
	"scribarium/internal/ui/paint"
	"scribarium/testkit"
)

// drawn is the real painter with the places it draws, its frames saying what
// was drawn in place of the drawing. Each subject's pages are in its own test.
type drawn struct {
	*paint.Painter
	atlaskit.Saying
}

func (p drawn) Front(of application.FrontPage) atlas.Drawn {
	return p.Said(p.Painter.Front(of), "front")
}

// rig is the app over what is built in and the tablet it runs on. Its store
// may be changed only between a frame seen and the next tap.
type rig struct {
	*atlaskit.Rig
	own   *testkit.Own
	store *commonkit.Kept[worded.State[application.Page]]
}

func newRig(t *testing.T) *rig {
	return &rig{Rig: atlaskit.NewRig(t), own: testkit.NewOwn(), store: &commonkit.Kept[worded.State[application.Page]]{}}
}

// start runs the app until the test ends.
func (r *rig) start() {
	painter := func(g layout.Geometry) Painter {
		p := paint.New(g, r.Fonts, screens.About{}).Showing(atlas.Pictures{Read: commonkit.Picture, Log: r.Log})
		return drawn{p, atlaskit.Says(p.Painter, r.Places)}
	}
	r.Runs(New(Deps{
		Tablet: r.Tablet(), Desk: application.Open(testkit.Sources(), r.own.Kept(), r.store, r.Books, r.Log),
		Painters: loop.Painters[Painter]{Landscape: painter(layout.Landscape), Portrait: painter(layout.Portrait)},
	}))
}

// opened is the app running, on the page a subject opens on.
func opened(t *testing.T, s application.Subject) *rig {
	r := newRig(t)
	r.start()
	r.Sees("front")
	if s != application.Front {
		r.Does(atlas.Open, slices.Index(application.Subjects, s))
	}
	return r
}

package app

import (
	"testing"

	worded "remarkablepro-common/application/atlas"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/keys"

	"scribarium/internal/application"
	"scribarium/internal/ui/layout"
	"scribarium/internal/ui/paint"
	"scribarium/testkit"
)

// FR-006, FR-007, FR-009: a page is kept and is there after a restart, which shows
// the front page; one that cannot be saved is said not to be.
func TestBookmarks(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Mechanisms)
	r.Sees("mechanisms: ")
	r.Does(atlas.Go, atlas.NavBookmarks)
	r.Sees("bookmarks 0")
	r.Does(atlas.Keep, 0)
	r.Sees("bookmarks 1", worded.NoteKept)

	again := newRig(t)
	again.store.State = r.store.State
	again.start()
	again.Sees("front")
	again.Does(atlas.Go, atlas.NavBookmarks)
	again.Sees("bookmarks 1")
	again.Does(atlas.Bookmark, 0)
	again.Sees("mechanisms: ")
	again.Does(atlas.Go, atlas.NavBookmarks)
	again.Sees("bookmarks 1")
	again.store.Err = commonkit.ErrDown
	again.Does(atlas.Remove, 0)
	again.Sees("bookmarks 1", worded.NoteNotKept)
}

// FR-010: the corner menu leads to the sources and the licence; Close ends the app.
func TestTheMenu(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Front)
	r.Menu(atlas.MenuFigures)
	r.Sees("licence " + worded.FiguresName)
	r.Screen.TapIn(layout.Portrait.StoryBack)
	r.Sees("menu")
	r.Screen.TapIn(layout.Portrait.Menu[atlas.MenuClose])
	<-r.Done
}

// FR-014, FR-015: what is typed is looked for; nothing found is said.
func TestFinding(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Front)
	r.Does(atlas.Go, atlas.NavFind)
	r.Sees("find")
	board := layout.Portrait.Lists.Keys
	r.Types(board, "zz")
	r.Key(board, "z", keys.Typing)
	r.Sees("find \"zzz\"", application.Open(testkit.Sources(), r.own.Kept(), r.store, r.Books, r.Log).Find("zzz").None)
}

// Every subject has a block of acts of its own, none of them the shared ones.
func TestTheActsStayApart(t *testing.T) {
	t.Parallel()
	seen := map[atlas.Act]bool{0: true}
	for _, a := range []atlas.Act{paint.CollectionActs, paint.ObjectActs, paint.MechanismsActs, paint.TimelineActs, paint.MakersActs, paint.InksActs, paint.SurfacesActs, paint.ScienceActs, paint.LaboratoryActs, paint.MyDeskActs, paint.FrontActs} {
		if seen[a] || a.Block() != a {
			t.Errorf("%d is no block of its own", a)
		}
		seen[a] = true
	}
}

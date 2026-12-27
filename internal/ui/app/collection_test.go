package app

import (
	"errors"
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/reader"

	"scribarium/internal/application"
	"scribarium/internal/ui/paint"
	"scribarium/testkit"
)

func (p drawn) Collection(h worded.Head, of application.CollectionPage) atlas.Drawn {
	return p.Said(p.Painter.Collection(h, of), "collection: %d families", len(of.Of))
}

func (p drawn) Family(h worded.Head, of application.FamilyPage) atlas.Drawn {
	return p.Said(p.Painter.Family(h, of), "family %s", of.ID)
}

func (p drawn) Kind(h worded.Head, of application.KindPage, says string) atlas.Drawn {
	return p.Said(p.Painter.Kind(h, of, says), "kind %s: %s", of.ID, says)
}

func (p drawn) Objects(h worded.Head, of application.ObjectsPage, page int) atlas.Drawn {
	return p.Said(p.Painter.Objects(h, of, page), "%d objects, page %d: %s%s", len(of.Of), page, of.Said, of.None)
}

func (p drawn) ChooseObjects(h worded.Head, of application.ChoosePage, page int) atlas.Drawn {
	return p.Said(p.Painter.ChooseObjects(h, of, page), "choosing, page %d: %s", page, of.Show)
}

// FR-001, FR-008: the subject opens from its tile, turns with the tablet and leads back to the
// front page.
func TestCollectionOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Collection)
	r.Sees("collection: 13 families")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("collection: 13 families")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// toKind goes from the families to a kind by the cards that lead there.
func (r *rig) toKind(id string) {
	r.T.Helper()
	all := testkit.Sources().Collection
	family := all.Kinds.One(id).Family
	r.Sees("collection: ")
	r.Does(paint.CollectionFamily, all.Families.Place(family))
	r.Sees("family " + family)
	r.Does(paint.CollectionKind, all.Kinds.Place(id))
	r.Sees("kind " + id)
}

// FR-012, FR-020, FR-021: a family's card opens it and a kind's card the kind; the list control
// goes back to each; the article says why it cannot be had.
func TestFromAFamilyToAKind(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Collection)
	r.toKind("quill")
	r.Web.Set(func(w *commonkit.Web) { w.Err = errors.New("no network") })
	r.Does(atlas.Read, 0)
	r.Sees("kind quill", reader.SaysFetching)
	r.Sees("kind quill", reader.SaysOffline)
	r.Does(paint.CollectionList, int(application.OfAKind))
	r.Sees("4 objects, page 0", "the kind Quill")
	r.Does(atlas.Go, atlas.NavFirst)
	r.toKind("quill")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("family reed-pens-and-quills")
	r.Does(atlas.Move, 1)
	r.Sees("family dip-pens")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("collection: ")
}

// FR-021: a way from a kind opens what it names; its photograph opens the object.
func TestLeavingAKind(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Collection)
	r.toKind("quill")
	all := testkit.Sources().Collection
	r.Does(paint.CollectionObject, all.Objects.Place(all.Kinds.One("quill").Object))
	r.Sees("object: ")
	r = opened(t, application.Collection)
	r.toKind("quill")
	r.Does(paint.CollectionWay, 0)
	r.Sees("mechanism cut_quill")
}

// FR-023, FR-024, FR-025: the list turns its pages; a choice leaves its page as it is, on the page
// of every museum too; the button opens the list; where nothing fits the choices are changed or
// cleared.
func TestChoosingObjects(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Collection)
	then := func(act atlas.Act, at int, says ...string) {
		t.Helper()
		r.Does(act, at)
		r.Sees(says...)
	}
	r.Sees("collection: ")
	then(paint.CollectionList, int(application.EveryObject), "158 objects, page 0")
	then(atlas.Turn, 1, "158 objects, page 1")
	then(paint.ToChoose, 0, "choosing, page 0: Show the 158 objects")
	then(atlas.Turn, 1, "choosing, page 1")
	then(paint.ChooseMuseum, 1, "choosing, page 1: Show the 21 objects")
	then(paint.CollectionList, int(application.TheChosen), "21 objects, page 0", "Cleveland Museum of Art")
	then(paint.ToChoose, 0, "choosing, page 0")
	const fifteenth = 10 // its place among the centuries
	then(paint.ChooseCentury, fifteenth, "choosing, page 0")
	then(paint.ChooseFamily, testkit.Sources().Collection.Families.Place("ball-pens"), "choosing, page 0: No object fits")
	then(paint.CollectionList, int(application.TheChosen), "0 objects", "No object fits: Ball pens; 15th century; Cleveland Museum of Art")
	then(paint.ToChoose, 0, "No object fits")
	then(paint.ClearChoices, 0, "choosing, page 0: Show the 158 objects")
}

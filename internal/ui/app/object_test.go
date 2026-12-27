package app

import (
	"strings"
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"scribarium/internal/application"
	"scribarium/internal/ui/layout"
	"scribarium/internal/ui/paint"
	"scribarium/testkit"
)

func (p drawn) Object(h worded.Head, of application.ObjectPage) atlas.Drawn {
	return p.Said(p.Painter.Object(h, of), "object: %s", of.ID)
}

func (p drawn) Compare(h worded.Head, of application.ComparePage) atlas.Drawn {
	var ids []string
	for _, o := range of.Of {
		ids = append(ids, o.ID)
	}
	return p.Said(p.Painter.Compare(h, of), "beside: %s; %s", strings.Join(ids, " "), of.Asks)
}

func (p drawn) Pick(h worded.Head, of application.PickPage, page int) atlas.Drawn {
	return p.Said(p.Painter.Pick(h, of, page), "pick page %d: %s", page, of.Asks)
}

// FR-008, FR-019: a tap on the object of the day opens its page, which turns with the tablet.
func TestTheObjectOfTheDayOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Front)
	r.Does(paint.SeeDay, 0)
	r.Sees("object: ")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("object: ")
}

// inFind opens the object or the maker of an ID out of what the search for a word finds.
func (r *rig) inFind(word, id string) {
	r.T.Helper()
	r.Does(atlas.Go, atlas.NavFind)
	r.Sees("find")
	r.Types(layout.Portrait.Lists.Keys, word)
	d := r.desk()
	for _, row := range d.Find(word).Rows {
		d.Look(row.At)
		if at := d.Page(); at.Collection.Object == id || at.Makers.Maker == id {
			r.Does(atlas.Look, row.At)
			return
		}
	}
	r.T.Fatalf("%q does not find %s", word, id)
}

// desk is another over the same data, to ask where things are.
func (r *rig) desk() *application.Desk {
	return application.Open(testkit.Sources(), r.own.Kept(), r.store, r.Books, r.Log)
}

const koto = "cleveland-museum-of-art-1971-168"

// FR-026: a way from an object opens the page of its kind.
func TestAnObjectLeadsOn(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Front)
	r.inFind("koto", koto)
	r.Sees("object: " + koto)
	r.Does(paint.ObjectLeadsOn, 0)
	r.Sees("kind inkstone")
}

// FR-029: Compare asks for an object, then shows the two; one more can be added, one changed and
// one taken out; Back lets a question go; a tap with nothing asked opens the object.
func TestComparing(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Front)
	r.inFind("koto", koto)
	r.Sees("object: " + koto)
	r.Does(paint.CompareIt, 0)
	r.Sees("pick page -1: Which object stands beside Inkstone in the Form")
	r.Does(paint.BackToBeside, 0)
	r.Sees("object: " + koto)
	r.Does(paint.CompareIt, 0)
	r.Sees("pick page -1")
	r.Does(atlas.Turn, 0)
	r.Sees("pick page 0")
	r.Does(paint.PickIt, 0)
	two := r.Sees("beside: " + koto + " ")
	r.Does(paint.AddBeside, 0)
	r.Sees("pick page -1")
	r.Does(atlas.Turn, 0)
	r.Sees("pick page 0")
	r.Does(paint.PickIt, 0)
	r.Sees("beside: " + koto + " ")
	r.Box(paint.TapBeside, 2)

	r.Does(paint.TakeOneOut, 0)
	r.Sees("Which one goes?")
	r.Does(paint.BackToBeside, 0)
	r.Sees("beside: "+koto+" ", "; ")
	r.Does(paint.TakeOneOut, 0)
	r.Sees("Which one goes?")
	r.Does(paint.TapBeside, 2)
	if again := r.Sees("beside: "); again.Kind != two.Kind {
		t.Errorf("the third is out: %q, not %q", again.Kind, two.Kind)
	}

	r.Does(paint.ChangeBeside, 0)
	r.Sees("Which one gives way?")
	r.Does(paint.TapBeside, 0)
	r.Sees("Which object takes the place of Inkstone in the Form")
	r.Does(atlas.Turn, 0)
	r.Sees("pick page 0")
	r.Does(paint.PickIt, 0)
	r.Sees("beside: ")
	r.Does(paint.TapBeside, 1)
	r.Sees("object: ")
}

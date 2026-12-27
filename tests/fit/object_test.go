package fit

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/ui/atlas"

	"scribarium/internal/application"
	"scribarium/internal/domain/collection"
)

// parts is how much of the work of a layout is done at once.
const parts = 4

// share are the things that one of the parts lays out.
func share[T any](all []T, part int) (some []T) {
	for i := part; i < len(all); i += parts {
		some = append(some, all[i])
	}
	return some
}

// FR-023, FR-026, FR-027: every object's page holds its whole record and the first of its words.
func TestObjectFits(t *testing.T) {
	parted(t, parts, func(r rig, part int) {
		for _, o := range share(r.Collection.Objects.All(), part) {
			r.SeeObject(o.ID)
			of := r.TheObject()
			for _, row := range of.Rows {
				r.Letters(o.ID, row.Value)
			}
			r.Letters(o.ID, of.Name+strings.Join(of.Words, "")+strings.Join(of.Also, "")+r.Head().Credit)
			r.Fits(o.ID, r.p.Object(r.Head(), of))
		}
	})
}

// FR-029: every object holds its words beside the two with the longest records, whichever place it
// has; two hold theirs, with a question and without.
func TestCompareFits(t *testing.T) {
	parted(t, parts, func(r rig, part int) {
		long := slices.Clone(r.Collection.Objects.All())
		slices.SortStableFunc(long, func(a, b collection.Object) int { return written(b) - written(a) })
		fits := func(id string) {
			for a := application.NothingAsked; a <= application.WhichGoes; a++ {
				r.Fits("beside "+id, r.p.Compare(r.Head(), r.TheCompare(a)))
			}
		}
		for _, o := range share(r.Collection.Objects.All(), part) {
			beside := slices.DeleteFunc(slices.Clone(long[:application.MostBeside]), func(l collection.Object) bool { return l.ID == o.ID })
			for _, id := range []string{o.ID, beside[0].ID, beside[1].ID} { // whatever stood there before gives way
				r.SeeObject(id)
				r.StartCompare()
			}
			fits(o.ID)
			r.TakeOut(application.MostBeside - 1)
			fits(o.ID)
		}
	})
}

func written(o collection.Object) int {
	return len(o.Name) + len(o.Maker) + len(o.Materials) + len(o.Size) + len(o.Place)
}

// FR-029: every page of the objects to pick from holds its cards.
func TestPickFits(t *testing.T) {
	over(t, func(r rig) {
		r.SeeObject(r.Collection.Objects.All()[0].ID)
		r.StartCompare()
		r.EachPage("the objects to pick", func(page int) atlas.Drawn { return r.p.Pick(r.Head(), r.ThePick(), page) })
	})
}

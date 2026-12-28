package fit

import (
	"testing"

	"remarkablepro-common/ui/atlas"

	"scribarium/internal/ui/paint"
)

// FR-102: the maps with the list of the countries, that of every country and that of what is on
// no map hold their words; each country has its number on a map; every row of a list is on one
// of its pages, once.
func TestWhereTheyWereMadeFits(t *testing.T) {
	over(t, func(r rig) {
		rooms := r.p.Geometry().Collection.Where.Rooms()
		list := func(what string) (rows int) {
			of := r.TheWhere(rooms)
			for _, row := range of.Rows {
				r.Letters(row.Name, row.Name+row.Under+row.Count)
			}
			r.Letters(what, of.Words+of.Title+of.Note)
			seen := map[int]int{}
			for page, last := 0, false; !last; page++ {
				d := r.p.Where(r.Head(), of, page)
				r.Fits(what, d)
				last = true
				for _, s := range d.Spots {
					switch s.Act {
					case paint.CollectionMade, paint.CollectionLand:
						seen[s.At]++
					case atlas.Turn:
						last = last && s.At <= page
					}
				}
			}
			for _, row := range of.Rows {
				if seen[row.At] != 1 {
					r.Errorf("%s: %s is listed %d times", what, row.Name, seen[row.At])
				}
			}
			return len(of.Rows)
		}
		r.SeeWhere(false)
		for i := range list("the countries") {
			r.SeeLandAt(i)
			list(r.TheWhere(rooms).Title)
		}
		r.SeeWhere(true)
		list("what is on no map")
	})
}

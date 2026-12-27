package application_test

import (
	"strings"
	"testing"

	. "scribarium/internal/application"
	"scribarium/internal/domain/collection"
)

// comparing is the desk with some objects side by side.
func comparing(ids ...string) desk {
	d := opened()
	d.SeeObject(ids[0])
	d.StartCompare()
	for _, id := range ids[1:] {
		d.PickFor(MostBeside)
		d.PickedObject(id)
	}
	return d
}

// kept is the name of the page kept last.
func kept(d desk) string {
	rows, _ := d.Bookmarks()
	return rows[0].Name
}

func besides(d desk) string {
	var ids []string
	for _, o := range d.TheCompare(NothingAsked).Of {
		ids = append(ids, o.ID)
	}
	return strings.Join(ids, " ")
}

// FR-029: the objects of the drawing side by side by seven rows, each value in its own column.
func TestSideBySide(t *testing.T) {
	t.Parallel()
	d := comparing(reed, quill, peace)
	of := d.TheCompare(NothingAsked)
	same(t, "the title", d.Head().Title, "Side by side")
	same(t, "the credit", d.Head().Credit, "Figures: each museum's record, CC0. Each photograph is credited on its object's page.")
	var rows []string
	for _, r := range of.Rows[0] {
		rows = append(rows, r.Name+": "+strings.Join(r.Cells, " | "))
	}
	same(t, "the rows", strings.Join(rows, "\n"), strings.Join([]string{
		"Date: 580\u2013640 | c. 1590 - c. 1596 | 1951",
		"Made in: Thebes, Byzantine Egypt | not known | not known",
		"Maker: not known | not known | Sheaffer Pen Inc., Fort Madison",
		"Family: Reed pens and quills | Reed pens and quills | Reservoir pens",
		"Materials: Reed | feather (material) | gold (metal); plastic",
		"Size: Overall: 10 3/8 x 1/4 in. (26.4 x 0.6 cm) | height 13.8 cm x diameter 0.6 cm | length 13.3 cm x width 1 cm",
		"Museum: The Metropolitan Museum of Art | Rijksmuseum | Rijksmuseum",
	}, "\n"))
	same(t, "one can go and none be added", of.Fewer && !of.More, true)
	same(t, "nothing is asked", of.Asks, "")
	same(t, "a tap changes one", d.TheCompare(WhichChanges).Asks, "Which one gives way? Tap it.")
	same(t, "or takes it out", d.TheCompare(WhichGoes).Asks, "Which one goes? Tap it.")
	d.Keep()
	same(t, "as a bookmark has it", strings.HasPrefix(kept(d), "Side by side: Pen, Quill pen from"), true)
}

// FR-029: there are never fewer than two side by side nor more than three.
func TestTwoOrThreeSideBySide(t *testing.T) {
	t.Parallel()
	d := comparing(reed)
	same(t, "one alone asks for another", d.Page().Collection.View, PickObject)
	same(t, "the question", d.ThePick().Asks, "Which object stands beside Pen?")
	d.First()
	same(t, "back to its page", d.Page().Collection.View, OneObject)
	same(t, "which it is", d.Page().Collection.Object, reed)

	d = comparing(reed, quill)
	of := d.TheCompare(NothingAsked)
	same(t, "one can be added and none go", of.More && !of.Fewer, true)
	d.PickFor(0)
	same(t, "the question for one that changes", d.ThePick().Asks, "Which object takes the place of Pen?")
	d.PickedObject(peace)
	same(t, "in its place", besides(d), peace+" "+quill)

	d.SeeObject(koto)
	d.StartCompare()
	same(t, "a third", besides(d), peace+" "+quill+" "+koto)
	d.SeeObject(reed)
	d.StartCompare()
	same(t, "the oldest gives way to a fourth", besides(d), quill+" "+koto+" "+reed)
	d.StartCompare()
	same(t, "one that is there stays", besides(d), quill+" "+koto+" "+reed)
	d.TakeOut(1)
	same(t, "one goes", besides(d), quill+" "+reed)
	d.TakeOut(0)
	same(t, "the last stands alone", d.Page().Collection.View, OneObject)
	same(t, "it is the one that stayed", d.Page().Collection.Object, reed)
}

// FR-029: every object that is not beside the others can be picked, once, under its family.
func TestEveryObjectCanBePicked(t *testing.T) {
	t.Parallel()
	d := comparing(reed, quill)
	d.PickFor(MostBeside)
	of := d.ThePick()
	same(t, "it opens at the family compared", of.Groups[of.Near].Name, "Reed pens and quills")
	same(t, "the last are of none", of.Groups[len(of.Groups)-1].Name, NoFamily)
	seen := map[string]bool{reed: true, quill: true}
	at := 0
	for _, g := range of.Groups {
		for _, o := range g.Of {
			same(t, o.ID+" is there once", seen[o.ID], false)
			same(t, "the one tapped", of.ID(at), o.ID)
			seen[o.ID] = true
			at++
		}
	}
	same(t, "all of them", len(seen), len(d.Collection.Objects.All()))
	same(t, "past the last", of.ID(at), "")
	same(t, "the title", d.Head().Title, "Pick an object")
	same(t, "the credit", strings.HasPrefix(d.Head().Credit, "Names and dates: "), true)
	d.Keep()
	same(t, "as a bookmark has it", kept(d), "Pick an object")
}

// FR-029: a family all of whose objects are beside the others is not there to pick from.
func TestAFamilyWithNothingToPick(t *testing.T) {
	t.Parallel()
	d := comparing(reed, quill)
	first := d.Collection.Families.All()[0].ID
	var some []collection.Object
	for _, o := range d.Collection.Objects.All() {
		if o.Family != first || o.ID == d.Collection.OfFamily(first)[0].ID {
			some = append(some, o)
		}
	}
	d.Collection = collection.New(d.Collection.Families.All(), d.Collection.Kinds.All(), some)
	d.PickFor(0)
	groups := len(d.ThePick().Groups)
	d.PickedObject(d.Collection.OfFamily(first)[0].ID)
	d.PickFor(1)
	same(t, "one group fewer", len(d.ThePick().Groups), groups-1)
}

// FR-029: what is too long for a page says that the rest is on the object's own.
func TestALongRecordIsShortened(t *testing.T) {
	t.Parallel()
	d := opened()
	const rest = "… (the rest is on its page)"
	cut := 0
	for _, o := range d.Collection.Objects.All() {
		d = comparing(o.ID, koto, reed)
		of := d.TheCompare(NothingAsked).Rows
		for _, r := range of[0] {
			same(t, "nothing is left out at first", strings.Contains(strings.Join(r.Cells, ""), "the rest"), false)
		}
		for _, r := range of[len(of)-1] {
			if strings.HasSuffix(r.Cells[0], rest) {
				cut++
			}
		}
	}
	same(t, "some are long", cut > 0, true)
}

// FR-006: a page kept from before whose objects are not all here has those that are.
func TestAKeptComparison(t *testing.T) {
	t.Parallel()
	for what, c := range map[string]struct {
		beside [MostBeside]string
		view   CollectionView
		want   CollectionView
		left   string
	}{
		"two are left":        {[MostBeside]string{"gone", reed, quill}, SideBySide, SideBySide, reed + " " + quill},
		"one is left":         {[MostBeside]string{"", reed, "gone"}, SideBySide, OneObject, reed},
		"none is left":        {[MostBeside]string{"gone"}, SideBySide, Families, ""},
		"one to pick beside":  {[MostBeside]string{reed}, PickObject, PickObject, reed},
		"none to pick beside": {[MostBeside]string{}, PickObject, Families, ""},
		"the same one twice":  {[MostBeside]string{reed, reed}, SideBySide, OneObject, reed},
	} {
		d := opened(Page{Subject: Collection, Collection: CollectionAt{View: c.view, Beside: c.beside, Place: -4}})
		d.Return(0)
		at := d.Page().Collection
		same(t, what, at.View, c.want)
		same(t, what+": its place", at.Place, 0)
		if c.want == OneObject {
			same(t, what+": the one that is", at.Object, c.left)
			continue
		}
		same(t, what+": those here", strings.TrimSpace(strings.Join(at.Beside[:], " ")), c.left)
	}
}

// FR-003: where the records have more than one licence none stands for all of them.
func TestRecordsOfTwoLicences(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, o := range d.Collection.Objects.All() {
		if o.Record != d.Collection.Objects.One(koto).Record {
			d = comparing(koto, o.ID)
			same(t, "the credit", d.Head().Credit, "Figures: each museum's record. Each photograph is credited on its object's page.")
			return
		}
	}
	t.Error("every record has the same licence")
}

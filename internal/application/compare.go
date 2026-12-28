package application

import (
	"slices"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/keyed"

	"scribarium/internal/domain/collection"
)

// leastBeside is how few objects can stand side by side (FR-029).
const leastBeside = 2

// Asking is what a tap on one of the objects side by side answers.
type Asking int

const (
	NothingAsked Asking = iota // it opens the object
	WhichChanges               // another takes its place
	WhichGoes
)

// BesideObject is one of the objects side by side or one to pick. Notice is the word for what is
// no original (FR-027).
type BesideObject struct {
	ID, Name, Notice, Under string
	Held                    bool // that there is a photograph of it
}

// ComparePage is two or three objects side by side. Rows say the same things of them, in fewer
// words from one to the next, for a page with no room for more.
type ComparePage struct {
	Of   []BesideObject
	Rows [][]atlas.Compared
	Asks string // the question a tap on one of them answers; empty for none
	// More and Fewer say that one can be added and one taken out.
	More, Fewer bool
}

// headLetters is how many letters of a name have room over a column.
const headLetters = 60

// TheCompare is that page while a is asked.
func (d *Desk) TheCompare(a Asking) ComparePage {
	of := d.beside()
	page := ComparePage{More: len(of) < MostBeside, Fewer: len(of) > leastBeside}
	switch a {
	case WhichChanges:
		page.Asks = "Which one gives way? Tap it."
	case WhichGoes:
		page.Asks = "Which one goes? Tap it."
	}
	for _, o := range of {
		page.Of = append(page.Of, BesideObject{ID: o.ID, Name: shortName(o, headLetters), Notice: o.Notice, Held: o.Picture != nil})
	}
	for _, most := range cellLetters {
		page.Rows = append(page.Rows, d.besideRows(of, most))
	}
	return page
}

// cellLetters are how much of a long record a cell may hold: more than any has, then less where
// the page has no room.
var cellLetters = []int{1000, 200, 140, 90, 60, 40}

// besideRows are the rows in the one order they stand in.
func (d *Desk) besideRows(of []*collection.Object, most int) (rows []atlas.Compared) {
	const rest = " (the rest is on its page)"
	for _, r := range []struct {
		name string
		told func(*collection.Object) string
	}{
		{"Date", func(o *collection.Object) string { return o.Date }},
		{"Made in", func(o *collection.Object) string { return o.MadeAt() }},
		{"Maker", func(o *collection.Object) string { return o.Maker }},
		{"Family", d.familyOf},
		{"Materials", func(o *collection.Object) string { return o.Materials }},
		{"Size", func(o *collection.Object) string { return o.Size }},
		{"Museum", func(o *collection.Object) string { return o.Museum }},
	} {
		row := atlas.Compared{Name: r.name}
		for _, o := range of {
			whole := or(r.told(o), NotKnown)
			cell := atlas.Shortened(whole, most)
			if cell != whole {
				cell += rest
			}
			row.Cells = append(row.Cells, cell)
		}
		rows = append(rows, row)
	}
	return rows
}

// creditedThere ends the credit of a page with several objects.
const creditedThere = " Each photograph is credited on its object's page."

// besideCredit names the licence of the records where all of them have one.
func (d *Desk) besideCredit() string {
	of := d.beside()
	licence := ", " + of[0].Record
	if slices.ContainsFunc(of, func(o *collection.Object) bool { return o.Record != of[0].Record }) {
		licence = ""
	}
	return "Figures: each museum's record" + licence + "." + creditedThere
}

// beside are the objects side by side; idsIn their IDs in at, each once, without those that are
// not here.
func (d *Desk) beside() (of []*collection.Object) {
	for _, id := range d.idsIn(&d.page.Collection) {
		of = append(of, d.Collection.Objects.One(id))
	}
	return of
}

func (d *Desk) idsIn(at *CollectionAt) (ids []string) {
	for _, id := range at.Beside {
		if d.Collection.Objects.One(id) != nil && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	return ids
}

// namesBeside are their names in one line.
func (d *Desk) namesBeside() string {
	var names []string
	for _, o := range d.beside() {
		names = append(names, shortName(o, fewLetters))
	}
	return atlas.InARow(names)
}

func (at *CollectionAt) setBeside(ids []string) {
	at.Beside = [MostBeside]string{}
	copy(at.Beside[:], ids)
}

// StartCompare puts the object showing beside those chosen before; where there is no place left
// the one that has stood there longest gives way. With none to stand beside it, it asks for one.
func (d *Desk) StartCompare() {
	at := &d.page.Collection
	at.setBeside(keyed.Into(d.idsIn(at), at.Object, MostBeside, MostBeside))
	if len(d.idsIn(at)) < leastBeside {
		d.PickFor(MostBeside)
		return
	}
	at.View = SideBySide
}

// BackToCompare shows the objects side by side; an object that stands alone on its own page.
func (d *Desk) BackToCompare() { d.page.Collection.settle(d.idsIn(&d.page.Collection), SideBySide) }

// settle goes to a view of the objects side by side where there are enough of them.
func (at *CollectionAt) settle(ids []string, v CollectionView) {
	switch at.View = v; {
	case len(ids) >= leastBeside || v == PickObject && len(ids) > 0:
	case len(ids) > 0:
		at.View, at.Object = OneObject, ids[0]
	default:
		at.View = Families
	}
}

// TakeOut takes the one in place i from those side by side.
func (d *Desk) TakeOut(i int) {
	at := &d.page.Collection
	at.setBeside(slices.Delete(d.idsIn(at), i, i+1))
	d.BackToCompare()
}

// PickFor asks which object stands in place i; past the last one it is that of one more.
func (d *Desk) PickFor(i int) {
	at := &d.page.Collection
	at.View, at.Place = PickObject, min(i, len(d.idsIn(at)))
}

// PickedObject puts an object where one was asked for.
func (d *Desk) PickedObject(id string) {
	at := &d.page.Collection
	at.setBeside(keyed.Into(d.idsIn(at), id, at.Place, MostBeside))
	d.BackToCompare()
}

// mendBeside puts back what a page kept from before has of these pages and no longer holds.
func (d *Desk) mendBeside(at *CollectionAt) {
	ids := d.idsIn(at)
	at.setBeside(ids)
	at.Place = min(max(0, at.Place), len(ids), MostBeside-1)
	if at.View == SideBySide || at.View == PickObject {
		at.settle(ids, at.View)
	}
}

// PickGroup is the objects of a family to pick from, by date.
type PickGroup struct {
	Name string
	Of   []BesideObject
}

// PickPage asks which object stands beside the others: every one that does not yet. Near is the
// group of what is compared.
type PickPage struct {
	Asks   string
	Groups []PickGroup
	Near   int
}

// ThePick is that page.
func (d *Desk) ThePick() PickPage {
	of, place := d.beside(), d.page.Collection.Place
	page, near := PickPage{Asks: "Which object stands beside " + d.namesBeside() + "?"}, of[0]
	if place < len(of) {
		near = of[place]
		page.Asks = "Which object takes the place of " + shortName(near, nameLetters) + "?"
	}
	add := func(name, family string) {
		var some []BesideObject
		for _, o := range d.Collection.OfFamily(family) {
			if !slices.Contains(of, o) {
				some = append(some, BesideObject{ID: o.ID, Name: shortName(o, nameLetters), Notice: o.Notice, Under: atlas.Shortened(madeAndHeld(o), cardLetters), Held: o.Picture != nil})
			}
		}
		if len(some) == 0 {
			return
		}
		if family == near.Family {
			page.Near = len(page.Groups)
		}
		page.Groups = append(page.Groups, PickGroup{name, some})
	}
	for _, f := range d.Collection.Families.All() {
		add(f.Name, f.ID)
	}
	add(NoFamily, "")
	return page
}

// ID is that of the object in place i among all of them.
func (p PickPage) ID(i int) string {
	for _, g := range p.Groups {
		if i < len(g.Of) {
			return g.Of[i].ID
		}
		i -= len(g.Of)
	}
	return ""
}

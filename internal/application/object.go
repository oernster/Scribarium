package application

import (
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"

	"scribarium/internal/domain/collection"
)

// ofAnObject reports whether a page of the collection is one object's or shows objects side by
// side.
func (v CollectionView) ofAnObject() bool {
	return v == OneObject || v == SideBySide || v == PickObject
}

// OnAnObject reports whether such a page is showing.
func (d *Desk) OnAnObject() bool {
	return d.page.Subject == Collection && d.page.Collection.View.ofAnObject()
}

// objectTopic is the desk as those pages use it. What is of the whole subject is
// collectionTopic's.
type objectTopic struct{ collectionTopic }

// Heading is the kind over an object's own name, so that a title which does not say what the thing
// is leaves nobody guessing (FR-026).
func (t objectTopic) Heading() string {
	switch t.page.Collection.View {
	case SideBySide:
		return "Side by side"
	case PickObject:
		return "Pick an object"
	}
	return t.sortOf(t.object())
}

func (t objectTopic) Credits() string {
	switch t.page.Collection.View {
	case SideBySide:
		return t.besideCredit()
	case PickObject:
		return "Names and dates: each museum's record." + creditedThere
	}
	return objectCredit(t.object())
}

func (t objectTopic) Reading() string { return "" }

func (t objectTopic) Enter() { t.page.Collection.View = Families }

// Lead goes from picking an object back to where that was asked for, from any other of these
// pages to the list of the objects: beside the maps where that is the one shown last and it holds
// the object.
func (t objectTopic) Lead() {
	switch at := &t.page.Collection; {
	case at.View == PickObject:
		t.BackToCompare()
	case t.fromTheMaps():
		t.where(at.Among.ID, at.Among.ID == "")
	default:
		at.View = AllObjects
	}
}

// fromTheMaps reports whether the object was opened from the list beside them.
func (t objectTopic) fromTheMaps() bool {
	at := t.page.Collection
	return at.View == OneObject && at.Among.Listing == MadeIn && t.object().Country == at.Among.ID
}

// Step goes round the objects by date: those made where this one was if it was opened from the maps.
func (t objectTopic) Step(n int) {
	at := &t.page.Collection
	switch {
	case t.fromTheMaps():
		among := t.Collection.MadeIn(at.Among.ID)
		here := slices.IndexFunc(among, func(o *collection.Object) bool { return o.ID == at.Object })
		at.Object = among[(here+n+len(among))%len(among)].ID
	case at.View == OneObject:
		at.Object = t.Collection.Objects.Beside(at.Object, n)
	}
}

func (t objectTopic) Called() string {
	switch t.page.Collection.View {
	case SideBySide:
		return "Side by side: " + t.namesBeside()
	case PickObject:
		return t.Heading()
	}
	return shortName(t.object(), nameLetters)
}

// Matter is the object; those side by side are about no one of them (FR-016).
func (t objectTopic) Matter() (atlas.Thing, bool) {
	if t.page.Collection.View != OneObject {
		return atlas.Thing{}, false
	}
	o := t.object()
	return atlas.Thing{Key: "object/" + o.ID, Name: shortName(o, nameLetters), Sort: "Object"}, true
}

// object is the one showing.
func (d *Desk) object() *collection.Object {
	return d.Collection.Objects.One(d.page.Collection.Object)
}

// sortOf is what an object is: its kind, else its family.
func (d *Desk) sortOf(o *collection.Object) string {
	if k := d.Collection.Kinds.One(o.Kind); k != nil {
		return k.Name
	}
	return d.familyOf(o)
}

func (d *Desk) familyOf(o *collection.Object) string {
	if f := d.Collection.Families.One(o.Family); f != nil {
		return f.Name
	}
	return NoFamily
}

// How many letters of an object's name or of the line under it have room in a list,
// of that line on a card and of each of a few names in one line.
const (
	nameLetters  = 48
	underLetters = 56
	cardLetters  = 50
	fewLetters   = 24
)

// shortName is an object's name in a list: as far as its colon where the whole is too long.
func shortName(o *collection.Object, most int) string {
	name := o.Name
	if atlas.Shortened(name, most) != name {
		name, _, _ = strings.Cut(name, ": ")
	}
	return atlas.Shortened(name, most)
}

// What an object's lines say where its record has no date or no museum.
const (
	noDateKnown   = "date " + NotKnown
	noMuseumKnown = "museum " + NotKnown
)

// madeAndHeld is an object's date with its museum.
func madeAndHeld(o *collection.Object) string {
	return or(o.Date, noDateKnown) + ", " + or(o.Museum, noMuseumKnown)
}

// objectEntries are the objects as Find has them: by the words of their names, by whoever made
// them and by their museums' own numbers (FR-014). What is no original says so first (FR-027).
func (d *Desk) objectEntries() (all []atlas.Findable[Page]) {
	of := d.Collection.Objects.All()
	for i := range of {
		o := &of[i]
		also := []string{o.Name, o.Maker, o.Number}
		for _, id := range o.Makers {
			also = append(also, d.Makers.One(id).Name)
		}
		under := madeAndHeld(o)
		if o.Notice != "" {
			under = o.Notice + ". " + under
		}
		all = append(all, atlas.Findable[Page]{
			Name: shortName(o, nameLetters), Under: atlas.Shortened(under, underLetters),
			Also: slices.DeleteFunc(also, func(s string) bool { return s == "" }),
			Page: Page{Subject: Collection, Collection: CollectionAt{View: OneObject, Object: o.ID}},
		})
	}
	return all
}

// ObjectPage is one object (FR-026).
type ObjectPage struct {
	ID, Name string
	Held     bool   // that there is a photograph of it
	Notice   string // the word for what is no original (FR-027); empty for one that is
	Rows     []atlas.Row
	Words    []string // none where no source has any
	Also     []string // the names of the pages it leads to
}

// TheObject is the one showing.
func (d *Desk) TheObject() ObjectPage {
	o := d.object()
	page := ObjectPage{ID: o.ID, Name: o.Name, Held: o.Picture != nil, Notice: o.Notice, Also: d.waysFromObject(o).Names()}
	if o.Words != nil {
		page.Words = o.Words.Sentences
	}
	for _, r := range [][2]string{
		{"Maker", o.Maker}, {"Date", o.Date}, {"Made in", o.MadeAt()}, {"Materials", o.Materials}, {"Size", o.Size}, {"Museum", o.Museum}, {"Its number", o.Number},
	} {
		page.Rows = append(page.Rows, atlas.Plain(r[0], or(r[1], NotKnown)))
	}
	return page
}

// waysFromObject are the pages of its kind (its family where it is of no one kind), of how that
// works, of the ink it writes with, of what it works together with and of whoever made it.
func (d *Desk) waysFromObject(o *collection.Object) (out atlas.Ways) {
	if k := d.Collection.Kinds.One(o.Kind); k != nil {
		out = d.toMechanisms(d.toKinds(out, k.ID), k.Mechanisms...)
		for _, id := range k.Inks {
			name := d.Inks.One(id).Title
			out = out.To(name, name+": the ink", func() { d.SeeInk(id) })
		}
		out = d.toKinds(out, d.partnerOf(k)...)
	} else if f := d.Collection.Families.One(o.Family); f != nil {
		out = out.To(f.Name, f.Whole, func() { d.SeeFamily(f.ID) })
	}
	for _, id := range o.Makers {
		name := d.Makers.One(id).Name
		out = out.To(name, name+": the maker", func() { d.SeeMaker(id) })
	}
	return out
}

func (d *Desk) toKinds(out atlas.Ways, ids ...string) atlas.Ways {
	for _, id := range ids {
		name := d.Collection.Kinds.One(id).Name
		out = out.To(name, name+": the kind", func() { d.SeeKind(id) })
	}
	return out
}

func (d *Desk) toMechanisms(out atlas.Ways, ids ...string) atlas.Ways {
	for _, id := range ids {
		name := d.Mechanisms.One(id).Name
		out = out.To(name, name+": how it works", func() { d.SeeMechanism(id) })
	}
	return out
}

// partnerOf is the kind that writes with what a kind of no mechanism of its own prepares, as the
// brush is that of the inkstone: of its family and with its ink. Where there are several, none.
func (d *Desk) partnerOf(k *collection.Kind) (ids []string) {
	if len(k.Mechanisms) > 0 {
		return nil
	}
	for _, o := range d.Collection.KindsOf(k.Family) {
		if len(o.Mechanisms) > 0 && slices.ContainsFunc(o.Inks, func(id string) bool { return slices.Contains(k.Inks, id) }) {
			ids = append(ids, o.ID)
		}
	}
	if len(ids) > 1 {
		return nil
	}
	return ids
}

// SeeFromObject opens the page in place i of those the object showing leads to.
func (d *Desk) SeeFromObject(i int) { d.waysFromObject(d.object())[i].See() }

// Where a photograph stands that somebody shared with everyone, not a museum: how its page's
// address starts and how a source of words from there does.
const (
	commons      = "Wikimedia Commons"
	onCommons    = "https://commons.wikimedia.org/"
	fromUploader = commons + ": "
)

// objectCredit names whoever gives an object's words, its record and its photograph with their
// licences, each once (FR-003). Words from Commons are their uploader's.
func objectCredit(o *collection.Object) string {
	var of []credits.Share
	if o.Words != nil {
		who := o.Words.From.Name
		if name, ok := strings.CutPrefix(who, fromUploader); ok {
			who = credits.Maker(name) + ", " + commons
		}
		of = append(of, credits.Share{What: "words", From: who, Licence: o.Words.From.Licence})
	}
	shared := strings.HasPrefix(o.Page, onCommons)
	record := credits.Share{What: "record", From: o.Museum, Licence: o.Record}
	if shared {
		record.From = commons
	}
	of = append(of, record)
	if p := o.Picture; p != nil {
		who := credits.Maker(p.Maker)
		if shared {
			who += ", " + commons
		}
		of = append(of, credits.Share{What: "photograph", From: who, Licence: p.Licence})
	}
	return credits.Shared(of...)
}

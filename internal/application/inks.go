package application

import (
	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"

	"scribarium/internal/domain/makers"
	"scribarium/internal/domain/matter"
)

// InksView is a page of this subject. What is kept has its number, so a new one goes at the end.
type InksView int

const (
	AllInks InksView = iota
	OneInk
	inksViews
)

// InksAt is where the reader is among the inks. Ink is the ID of the one last looked at.
type InksAt struct {
	View InksView
	Ink  string
}

// inksTopic is the desk as this subject uses it.
type inksTopic struct{ ofSubject }

func (t inksTopic) Basis() string { return sourced }

// one is the ink whose page shows; nil for the page of them all.
func (t inksTopic) one() *matter.Ink {
	if t.page.Inks.View != OneInk {
		return nil
	}
	return t.ink()
}

func (t inksTopic) Heading() string {
	if i := t.one(); i != nil {
		return i.Title
	}
	return Inks.String()
}

func (t inksTopic) Called() string { return t.Heading() }

func (t inksTopic) Credits() string {
	i := t.one()
	if i == nil {
		return listCredit
	}
	_, from := t.measuredRows(i.Measured)
	return new(crediting).words(i.Words...).words(i.Light...).words(i.Water...).words(i.Time...).figures(from...).picture("Photograph", i.Picture).line()
}

func (t inksTopic) Reading() string {
	if i := t.one(); i != nil {
		return i.Article
	}
	return ""
}

func (t inksTopic) Mend(p *Page) {
	at := &p.Inks
	if at.View < 0 || at.View >= inksViews || at.View == OneInk && t.Desk.Inks.One(at.Ink) == nil {
		at.View = AllInks
	}
}

func (t inksTopic) Enter() { t.page.Inks.View = AllInks }
func (t inksTopic) Lead()  { t.page.Inks.View = AllInks }

func (t inksTopic) Step(n int) {
	if i := t.one(); i != nil {
		t.page.Inks.Ink = t.Inks.Beside(i.ID, n)
	}
}

func (t inksTopic) Matter() (atlas.Thing, bool) {
	i := t.one()
	if i == nil {
		return atlas.Thing{}, false
	}
	return atlas.Thing{Key: "ink/" + i.ID, Name: i.Title, Sort: "Ink"}, true
}

func (t inksTopic) Entries() (all []atlas.Findable[Page]) {
	for _, i := range t.Inks.All() {
		all = append(all, atlas.Findable[Page]{
			Name: i.Title, Under: Inks.String() + ": " + i.Group.String(), Also: articleToo(i.Title, i.Article),
			Page: Page{Subject: Inks, Inks: InksAt{View: OneInk, Ink: i.ID}},
		})
	}
	return all
}

// articleToo is the other name a thing goes by: that of its article, none where it is the same.
func articleToo(title, article string) []string {
	if article == "" || article == title {
		return nil
	}
	return []string{article}
}

func (t inksTopic) Behind() (heading string, words []string) {
	var of []cited.Words
	var ids []string
	for _, i := range t.Inks.All() {
		of = append(append(append(append(of, i.Words...), i.Light...), i.Water...), i.Time...)
		ids = append(ids, i.Measured...)
	}
	return Inks.String(), append([]string{
		"An ink's page names what it is made of; it gives no amounts and no way to make one.",
		TrueColour + " A photograph shows the ink, what was written with it or what it is made from.",
		"How an ink stands light, water and time is told apart. What no source read here says is not known. Where two sources differ both are shown, each with its name.",
		"Each figure stands with what it was measured at. Where its source gives no temperature the page says that it is not known.",
		readOnTheDay,
	}, t.sourcesOf(of, ids)...)
}

// sourcesOf are the sources of some words and of some figures by their IDs.
func (d *Desk) sourcesOf(of []cited.Words, ids []string) []string {
	_, from := d.measuredRows(ids)
	for _, s := range from {
		of = append(of, cited.Words{From: s})
	}
	return credits.Sources(of)
}

// ink is the one last looked at.
func (d *Desk) ink() *matter.Ink { return d.Inks.One(d.page.Inks.Ink) }

// TheInks is the page of them all.
func (d *Desk) TheInks() (l MatterList) {
	l.Makers = MakersOf(makers.Ink)
	for at, i := range d.Inks.All() {
		l.add(int(i.Group), i.Group.String(), cardOf(at, i.ID, i.Title, i.Photograph), i.ID == d.page.Inks.Ink)
	}
	return l
}

// SeeInkAt shows the ink in place i of them all.
func (d *Desk) SeeInkAt(i int) { d.SeeInk(d.Inks.All()[i].ID) }

// TrueColour stands on every ink's page (FR-059).
const TrueColour = "The ink's true colour is not shown."

// Stand is how an ink stands one thing: what each source says of it, none where none does.
type Stand struct {
	Name string
	Told []OneTold
}

// InkPage is one ink (FR-056).
type InkPage struct {
	Key, Caption string // the ID its photograph is kept under, empty for none; what is on it
	Tellings     []string
	Stands       [3]Stand
	Measured     []MeasuredRow
	Also         []string
	Article      bool
}

// TheInk is that page.
func (d *Desk) TheInk() InkPage {
	i := d.ink()
	page := InkPage{
		Tellings: tellings(i.Words), Stands: [3]Stand{{"Light", toldBy(i.Light)}, {"Water", toldBy(i.Water)}, {"Time", toldBy(i.Time)}},
		Also: d.waysFromInk(i).Names(), Article: i.Article != "",
	}
	page.Measured, _ = d.measuredRows(i.Measured)
	if i.Picture != nil {
		page.Key = i.ID
	}
	page.Caption, _ = captionOf(i.Photograph)
	return page
}

// waysFromInk are the instruments that write with an ink, the surfaces joined to it and the
// principles behind it.
func (d *Desk) waysFromInk(i *matter.Ink) (out atlas.Ways) {
	for _, k := range d.Collection.Using(i.ID) {
		out = append(out, d.wayToKind(k))
	}
	for _, id := range i.Surfaces {
		out = append(out, d.wayToSurface(id))
	}
	for _, p := range d.Science.Behind(i.ID) {
		out = append(out, atlas.Way{Name: p.Title, See: func() { d.SeePrinciple(p.ID) }})
	}
	return out
}

// FollowInk goes where way i of the ink showing leads.
func (d *Desk) FollowInk(i int) { d.waysFromInk(d.ink())[i].See() }

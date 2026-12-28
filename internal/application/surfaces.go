package application

import (
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/cited"

	"scribarium/internal/domain/collection"
	"scribarium/internal/domain/makers"
	"scribarium/internal/domain/matter"
)

// SurfacesView is a page of this subject. What is kept has its number, so a new one goes at the
// end.
type SurfacesView int

const (
	AllSurfaces SurfacesView = iota
	OneSurface
	surfacesViews
)

// SurfacesAt is where the reader is among the surfaces. Surface is the ID of the one last looked
// at.
type SurfacesAt struct {
	View    SurfacesView
	Surface string
}

// surfacesTopic is the desk as this subject uses it.
type surfacesTopic struct{ ofSubject }

func (t surfacesTopic) Basis() string { return sourced }

// one is the surface whose page shows; nil for the page of them all.
func (t surfacesTopic) one() *matter.Surface {
	if t.page.Surfaces.View != OneSurface {
		return nil
	}
	return t.surface()
}

func (t surfacesTopic) Heading() string {
	if s := t.one(); s != nil {
		return s.Title
	}
	return Surfaces.String()
}

func (t surfacesTopic) Called() string { return t.Heading() }

func (t surfacesTopic) Credits() string {
	s := t.one()
	if s == nil {
		return listCredit
	}
	_, from := t.measuredRows(s.Measured)
	return new(crediting).words(s.Words...).words(wroteWords(s)...).figures(from...).picture("Photograph", s.Picture).line()
}

// wroteWords are the sentences that say what wrote on a surface.
func wroteWords(s *matter.Surface) (out []cited.Words) {
	for _, w := range s.Wrote {
		if w.Words != nil {
			out = append(out, *w.Words)
		}
	}
	return out
}

func (t surfacesTopic) Reading() string {
	if s := t.one(); s != nil {
		return s.Article
	}
	return ""
}

func (t surfacesTopic) Mend(p *Page) {
	at := &p.Surfaces
	if at.View < 0 || at.View >= surfacesViews || at.View == OneSurface && t.Desk.Surfaces.One(at.Surface) == nil {
		at.View = AllSurfaces
	}
}

func (t surfacesTopic) Enter() { t.page.Surfaces.View = AllSurfaces }
func (t surfacesTopic) Lead()  { t.page.Surfaces.View = AllSurfaces }

func (t surfacesTopic) Step(n int) {
	if s := t.one(); s != nil {
		t.page.Surfaces.Surface = t.Surfaces.Beside(s.ID, n)
	}
}

func (t surfacesTopic) Matter() (atlas.Thing, bool) {
	s := t.one()
	if s == nil {
		return atlas.Thing{}, false
	}
	return atlas.Thing{Key: "surface/" + s.ID, Name: s.Title, Sort: "Surface"}, true
}

func (t surfacesTopic) Entries() (all []atlas.Findable[Page]) {
	for _, s := range t.Surfaces.All() {
		all = append(all, atlas.Findable[Page]{
			Name: s.Title, Under: Surfaces.String() + ": " + s.Group.String(), Also: articleToo(s.Title, s.Article),
			Page: Page{Subject: Surfaces, Surfaces: SurfacesAt{View: OneSurface, Surface: s.ID}},
		})
	}
	return all
}

func (t surfacesTopic) Behind() (heading string, words []string) {
	var of []cited.Words
	var ids []string
	for i := range t.Surfaces.All() {
		s := &t.Surfaces.All()[i]
		of = append(append(of, s.Words...), wroteWords(s)...)
		ids = append(ids, s.Measured...)
	}
	return Surfaces.String(), append([]string{
		"A surface's page tells what it is and what wrote on it. It does not say that nothing else did.",
		"Each figure stands with what it was measured at. The numbers of the inks beside the strength of papers are those of the report they were measured for.",
		readOnTheDay,
	}, t.sourcesOf(of, ids)...)
}

// surface is the one last looked at.
func (d *Desk) surface() *matter.Surface { return d.Surfaces.One(d.page.Surfaces.Surface) }

// TheSurfaces is the page of them all.
func (d *Desk) TheSurfaces() (l MatterList) {
	l.Makers = MakersOf(makers.Paper)
	for at, s := range d.Surfaces.All() {
		l.add(int(s.Group), s.Group.String(), cardOf(at, s.ID, s.Title, s.Photograph), s.ID == d.page.Surfaces.Surface)
	}
	return l
}

// SeeSurfaceAt shows the surface in place i of them all.
func (d *Desk) SeeSurfaceAt(i int) { d.SeeSurface(d.Surfaces.All()[i].ID) }

// WroteOn is an instrument that wrote on a surface with the words that say so.
type WroteOn struct{ Name, Words string }

// SurfacePage is one surface (FR-061).
type SurfacePage struct {
	Key, Caption, Under string // the ID its photograph is kept under, empty for none; what is on it
	Tellings            []string
	Measured            []MeasuredRow
	Wrote               []WroteOn
	Also                []string
	Article             bool
}

// TheSurface is that page.
func (d *Desk) TheSurface() SurfacePage {
	s := d.surface()
	told, others := d.writersOn(s)
	page := SurfacePage{Tellings: tellings(s.Words), Also: d.waysFromSurface(s, others).Names(), Article: s.Article != ""}
	for _, w := range told {
		page.Wrote = append(page.Wrote, WroteOn{w.kind.Name, w.words})
	}
	page.Measured, _ = d.measuredRows(s.Measured)
	if s.Picture != nil {
		page.Key = s.ID
	}
	page.Caption, page.Under = captionOf(s.Photograph)
	return page
}

// writer is a kind of instrument with what is said of its writing on a surface.
type writer struct {
	kind  *collection.Kind
	words string
}

// writersOn are the instruments that wrote on a surface: those a sentence tells of, then the
// others. The data name every kind joined to a surface with it. Where no sentence tells of one, all
// of them are told of by what they write on.
func (d *Desk) writersOn(s *matter.Surface) (told []writer, others []*collection.Kind) {
	for _, w := range s.Wrote {
		k := d.Collection.Kinds.One(w.Kind)
		if w.Words != nil {
			told = append(told, writer{k, strings.Join(w.Words.Sentences, " ")})
		} else {
			others = append(others, k)
		}
	}
	if len(told) > 0 {
		return told, others
	}
	for _, k := range others {
		told = append(told, writer{k, "Writes on: " + or(k.On, NotKnown)})
	}
	return told, nil
}

// waysFromSurface are the inks joined to a surface, the instruments its page tells nothing more
// of and the surfaces near to it.
func (d *Desk) waysFromSurface(s *matter.Surface, others []*collection.Kind) (out atlas.Ways) {
	for _, i := range d.Inks.On(s.ID) {
		out = append(out, d.wayToInk(i))
	}
	for _, k := range others {
		out = append(out, d.wayToKind(k))
	}
	for _, id := range s.Near {
		out = append(out, d.wayToSurface(id))
	}
	return out
}

// FollowSurface goes where way i of the surface showing leads; SeeWriter to the page of the
// instrument in place i of those told of.
func (d *Desk) FollowSurface(i int) {
	_, others := d.writersOn(d.surface())
	d.waysFromSurface(d.surface(), others)[i].See()
}

func (d *Desk) SeeWriter(i int) {
	told, _ := d.writersOn(d.surface())
	d.SeeKind(told[i].kind.ID)
}

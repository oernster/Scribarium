package paint

import (
	"image"
	"slices"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"scribarium/internal/application"
)

// What a tap on a page of the collection asks for.
const (
	CollectionFamily atlas.Act = CollectionActs + iota // the one in place At of them all
	CollectionKind
	CollectionObject
	CollectionWay  // the way At from a kind
	CollectionList // the objects of the application.Listing At
	ToChoose
	ClearChoices
	ChooseFamily // the choice At, as those after it, in the order of application.Part
	ChooseRegion
	ChooseCentury
	ChooseMuseum
	ToWhere        // the maps of where they were made: 0 with the countries listed, 1 with what is on none
	CollectionLand // the country in place At of that list
	CollectionMap  // a map: atlas.TheWorld or atlas.TheNear
	CollectionMade // an object of the list beside the maps, by its place among all of them
)

const chooseLabel = "Choose"

// Collection draws the families, the objects in none and how many of each there are (FR-020).
func (p *Painter) Collection(h worded.Head, of application.CollectionPage) atlas.Drawn {
	const (
		firstDown, step = 105, 97 // from the top of the last card to the first total; to the next
		numberX, whatX  = 170, 190
		numberPx        = 58
	)
	s := p.head(h)
	at := s.g.Collection.Families
	p.sorts(s, of.Of, at, CollectionFamily)
	n := len(of.Of)
	if of.Stray.Name != "" {
		p.sorted(s, at[n], of.Stray)
		s.Spot(at[n], CollectionList, int(application.OfNoFamily))
		n++
	}
	for i, r := range of.Totals {
		y := at[n].Min.Y + firstDown + i*step
		s.Label(r.Value, image.Pt(at[n].Min.X+numberX, y), numberX, numberPx, canvas.SansBold, canvas.End)
		s.Label(r.Label, image.Pt(at[n].Min.X+whatX, y), at[n].Dx()-whatX, atlas.LabelPx, canvas.Sans, canvas.Start)
	}
	s.Pressed(s.g.Along(3), atlas.Button{Label: "All by date", Act: CollectionList, At: int(application.EveryObject)}, atlas.Button{Label: "Where they were made", Act: ToWhere}, atlas.Button{Label: chooseLabel, Act: ToChoose})
	return s.Finish(h)
}

// sorts draws families or kinds as cards, each asking for act at its place among them all.
func (p *Painter) sorts(s *sheet, of []application.SortCard, at []image.Rectangle, act atlas.Act) {
	for i, c := range of {
		p.sorted(s, at[i], c)
		s.Spot(at[i], act, c.At)
	}
}

// sorted draws one card: its photograph over its name, how it marks where that is told and how many
// it has. A name that asks for a second line takes it from the photograph.
func (p *Painter) sorted(s *sheet, r image.Rectangle, c application.SortCard) {
	const (
		inside, aside, under     = 10, 6, 20  // round the photograph; from the edge to the words; under the last line
		familyPx, kindPx         = 42, 44     // of the name
		linePx, countPx          = 32, 36     // of the lines under it, where there are two and where there is one
		step, nameUp, twoStep    = 42, 44, 40 // from line to line; from the name to the count; between the lines of a name
		over, leastName, inLines = 36, 32, 2  // from the photograph to the name
		twoPx                    = 38         // of a name on two lines at most
		nameAside                = 8          // how much narrower a name stands than the lines under it
	)
	s.Card(r)
	mid, room := r.Min.X+r.Dx()/2, r.Dx()-aside-aside
	y := r.Max.Y - under
	namePx, px := kindPx, countPx
	if c.Marks != "" {
		namePx, px = familyPx, linePx
	}
	s.Shrunk(c.Count, image.Pt(mid, y), room, canvas.Sans, canvas.Middle, px, atlas.LeastPx)
	if c.Marks != "" {
		y -= step
		s.Shrunk(c.Marks, image.Pt(mid, y), room, canvas.Sans, canvas.Middle, px, atlas.LeastPx)
	}
	y -= nameUp
	name, size := s.InLines(c.Name, room-nameAside, namePx, leastName, 1)
	if len(name) > 1 {
		name, size = s.InLines(c.Name, room-nameAside, twoPx, atlas.LeastPx, inLines)
	}
	y -= (len(name) - 1) * twoStep
	photo := image.Rect(r.Min.X+inside, r.Min.Y+inside, r.Max.X-inside, y-over)
	for i, l := range name {
		s.Label(l, image.Pt(mid, y+i*twoStep), room, size, canvas.SansBold, canvas.Middle)
	}
	if c.Object != "" {
		s.Photographs(p.photographs, true, false, atlas.Shown{Key: c.Object, Held: true, Box: photo})
		return
	}
	p.likeness(s, photo, c.Likeness, true)
}

// likeness draws what shows a kind of which no object is held (FR-022).
func (p *Painter) likeness(s *sheet, r image.Rectangle, of application.Likeness, small bool) {
	switch {
	case of.Of != "":
		s.Photographs(p.photographs, small, false, atlas.Shown{Key: ofAKind + of.Of, Held: true, Box: r})
	case of.Drawing != nil:
		s.drawnSmall(*of.Drawing, r)
	default:
		s.Without(application.NoPhotograph, "none", r)
	}
}

// Family draws one family with its kinds (FR-020).
func (p *Painter) Family(h worded.Head, of application.FamilyPage) atlas.Drawn {
	const (
		heading             = "How it marks"
		aside, inside       = 24, 24
		kindsDown, allDown  = 60, 128
		wordsDown, foot     = 206, 6
		bigPx, leastBig, px = 54, 36, atlas.KeyPx
	)
	s, c := p.head(h), p.g.Collection.Marks
	from := s.Label(heading, image.Pt(c.X, c.TitleY), c.Room, atlas.LabelPx, canvas.SansBold, canvas.Start) + aside
	s.Label(of.Marks, image.Pt(from, c.TitleY), c.X+c.Room-from, atlas.LabelPx, canvas.Sans, canvas.Start)
	cards := of.Of
	if of.Loose.Name != "" {
		cards = append(slices.Clone(cards), of.Loose)
	}
	at, beside := s.g.KindCards(len(cards))
	p.sorts(s, of.Of, at, CollectionKind)
	if last := len(of.Of); len(cards) > last {
		p.sorted(s, at[last], of.Loose)
		if of.Many {
			s.Spot(at[last], CollectionList, int(application.OfNoKind))
		} else {
			s.Spot(at[last], CollectionObject, of.Loose.At)
		}
	}
	x, room := beside.Min.X+inside, beside.Dx()-inside
	s.Shrunk(of.Kinds, image.Pt(x, beside.Min.Y+kindsDown), room, canvas.SansBold, canvas.Start, bigPx, leastBig)
	s.Shrunk(of.Objects, image.Pt(x, beside.Min.Y+allDown), room, canvas.SansBold, canvas.Start, bigPx, leastBig)
	if of.Told != "" {
		s.Passages([]string{of.Told}, 1, atlas.Passage{Column: atlas.Column{X: x, Room: room, TitleY: beside.Min.Y + wordsDown}, Foot: beside.Max.Y - foot, Px: px})
	}
	s.Footed(listOf(of.All, application.OfAFamily), false, "")
	return s.Finish(h)
}

// listOf is the button to a list of objects; none where it has no label.
func listOf(label string, l application.Listing) []atlas.Button {
	if label == "" {
		return nil
	}
	return []atlas.Button{{Label: label, Act: CollectionList, At: int(l)}}
}

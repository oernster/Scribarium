package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"scribarium/internal/application"
	"scribarium/internal/ui/layout"
	"scribarium/internal/ui/theme"
)

// How tall the parts of the sections of a maker's page are.
const (
	momentTall             = 78
	patentTall, columnTall = 52, 48         // a patent; the names of their columns
	betweenSections        = 10             // over a heading that stands under another section
	mostPicture            = 430            // the box of what somebody made
	leastPicture           = 260            // where the words leave it no more
	overSections           = 22             // the least from the words to the sections
	oneEdge                = 3              // of the box of a picture
	oneInside              = 10             // from it to the picture
	oneFoot                = 62             // under a picture, for its words
	underPictures          = 12             // from the pictures to what stands under them
	labelStep              = atlas.KeyPx    // from one line under a picture to the next
	most                   = 2              // lines there
	labelUp                = oneFoot/2 - 15 // from the foot of the box to the last of them
)

// Maker draws one person or one firm (FR-051, FR-054); says is what came of asking for the
// article.
func (p *Painter) Maker(h worded.Head, of application.MakerPage, says string) atlas.Drawn {
	const lifePx = 44
	s, at := p.head(h), p.g.Makers.One
	told, under := at.Told, at.Box.Max.Y+at.Under
	if of.Firm { // it has no portrait, so its words have the whole width
		at.Life.X, at.Life.Room, at.Role.X, at.Role.Room = at.Page.X, at.Page.Room, at.Page.X, at.Page.Room
		told, under = atlas.Flow{Beside: at.Page}, 0
	} else {
		p.portrait(s, of)
	}
	s.Shrunk(of.Life, image.Pt(at.Life.X, at.Life.TitleY), at.Life.Room, canvas.SansBold, canvas.Start, lifePx, atlas.LeastPx)
	s.Shrunk(of.Role, image.Pt(at.Role.X, at.Role.TitleY), at.Role.Room, canvas.SerifItalic, canvas.Start, atlas.SmallPx, atlas.LeastPx)

	foot := s.Over(of.Also, at.Leads)
	least := leastSections(of, s.g.Wide())
	told.Foot = foot
	if least > 0 {
		told.Foot -= least + overSections
	}
	end := s.Told(of.Words, of.Must, told, layout.MakerPx, layout.LeastPx)
	p.sections(s, of, image.Rect(at.Page.X, max(under, end+overSections), at.Page.X+at.Page.Room, foot))
	s.LeadOn(of.Also, at.Leads, MakerLeadsOn)
	s.Footed(nil, of.Read, says)
	return s.Finish(h)
}

// portrait draws that of a person in its box: the words that say what it is under one that is no
// likeness, other words in the place of none (FR-052).
func (p *Painter) portrait(s *sheet, of application.MakerPage) {
	const caption, down = 44, 34
	at := s.g.Makers.One
	s.Card(at.Box)
	photo := at.Photo
	if of.Unlike != "" {
		photo.Max.Y -= caption
		s.Shrunk(of.Unlike, image.Pt(photo.Min.X+photo.Dx()/2, photo.Max.Y+down), photo.Dx(), canvas.SerifItalic, canvas.Middle, atlas.AxisPx, atlas.LeastPx)
	}
	s.Photographs(p.photographs, false, false, atlas.Shown{Key: ofAPerson + of.ID, Held: of.Held, Box: photo, Otherwise: func(r image.Rectangle) { s.Word(application.NoPortrait, r) }})
}

// momentsTall and patentsTall are what those of a maker take with their heading; 0 for none.
func momentsTall(of application.MakerPage) int {
	if len(of.Moments) == 0 {
		return 0
	}
	return atlas.HeadBar + len(of.Moments)*momentTall
}

func patentsTall(of application.MakerPage) int {
	if len(of.Patents) == 0 {
		return 0
	}
	return atlas.HeadBar + columnTall + len(of.Patents)*patentTall
}

// inARow is how much two sections take, one under the other.
func inARow(a, b int) int {
	if a > 0 && b > 0 {
		return a + betweenSections + b
	}
	return a + b
}

func pictured(of application.MakerPage) bool { return of.Shows != "" || len(of.Objects) > 0 }

// leastSections is the least that the sections of a maker's page take: the pictures beside the
// rest where the page is wide, over it where it is not. With no pictures a wide page has the
// moments beside the patents.
func leastSections(of application.MakerPage, wide bool) int {
	moments, patents, pictures := momentsTall(of), patentsTall(of), 0
	if pictured(of) {
		pictures = atlas.HeadBar + leastPicture
	}
	rest := inARow(moments, patents)
	switch {
	case wide && pictures > 0:
		return max(pictures, rest)
	case wide:
		return max(moments, patents)
	case pictures > 0 && rest > 0:
		return pictures + underPictures + rest
	}
	return pictures + rest
}

// sections draws what somebody made, the moments they have a part in and their patents from the
// top of r.
func (p *Painter) sections(s *sheet, of application.MakerPage, r image.Rectangle) {
	at := s.g.Makers.One
	wide, rest := s.g.Wide(), r
	if pictured(of) {
		box := r
		stands := inARow(momentsTall(of), patentsTall(of))
		if wide && stands > 0 {
			box.Max.X, rest.Min.X = r.Min.X+at.Side, r.Min.X+at.Side+at.Aside
		} else if stands > 0 {
			box.Max.Y -= stands + underPictures
		}
		box.Max.Y = min(box.Max.Y, box.Min.Y+atlas.HeadBar+mostPicture)
		p.pictures(s, of, box)
		if !wide {
			rest.Min.Y = box.Max.Y + underPictures
		}
	} else if wide && len(of.Moments) > 0 && len(of.Patents) > 0 {
		halves := atlas.Grid(r, 2, 1, at.Aside)
		s.moments(of.Moments, halves[0])
		s.patents(of.Patents, halves[1])
		return
	}
	s.moments(of.Moments, rest)
	if taken := momentsTall(of); taken > 0 {
		rest.Min.Y += taken + betweenSections
	}
	s.patents(of.Patents, rest)
}

// heading draws one over a section; it answers where what is under it starts.
func (s *sheet) heading(r image.Rectangle, title string) int {
	foot := r.Min.Y + atlas.HeadBar
	s.Barred(image.Rect(r.Min.X, r.Min.Y, r.Max.X, foot), title)
	return foot
}

// moments draws those a maker has a part in, a row to each that leads to its page. With none it
// draws nothing.
func (s *sheet) moments(of []application.MakerMoment, r image.Rectangle) {
	const (
		inside, apart          = 6, 24
		datePx, labelPx, sorts = atlas.KeyPx, atlas.SmallPx, atlas.AxisPx
		leastDate              = 130 // from the edge of the row to its label
	)
	if len(of) == 0 {
		return
	}
	y := s.heading(r, "Moments")
	from := leastDate
	for _, m := range of {
		from = max(from, inside+s.WidthOf(m.Date, datePx, canvas.Sans)+apart)
	}
	for i, m := range of {
		mid := y + momentTall/2
		s.Say(m.Date, image.Pt(r.Min.X+inside, mid+screens.LabelDrop(datePx)), datePx, canvas.Sans, theme.Black, canvas.Start)
		s.Say(m.Sort, image.Pt(r.Max.X-inside, mid+screens.LabelDrop(sorts)), sorts, canvas.SerifItalic, theme.Black, canvas.End)
		room := r.Dx() - from - s.WidthOf(m.Sort, sorts, canvas.SerifItalic) - inside - apart
		s.InTwo(m.Label, image.Pt(r.Min.X+from, mid), room, labelPx, canvas.SansBold, canvas.Start)
		s.Spot(image.Rect(r.Min.X, y, r.Max.X, y+momentTall), OpenTheirMoment, i)
		y += momentTall
		s.Ruled(r.Min.X, r.Max.X, y)
	}
}

// patents draws the number of each patent with the day it was filed and the day it was granted.
// With none it draws nothing.
func (s *sheet) patents(of []application.MakerPatent, r image.Rectangle) {
	const (
		inside, down, headDown = 6, 38, 36
		px, headPx, apart      = 36, atlas.AxisPx, 12
		filed, granted         = 0.3, 0.66 // of the width, where those columns start
	)
	if len(of) == 0 {
		return
	}
	y := s.heading(r, "Patents held here")
	at := []int{r.Min.X + inside, r.Min.X + int(filed*float64(r.Dx())), r.Min.X + int(granted*float64(r.Dx())), r.Max.X + apart}
	row := func(words [3]string, y, px int, first, rest canvas.Style) {
		for i, w := range words {
			in := rest
			if i == 0 {
				in = first
			}
			s.Shrunk(w, image.Pt(at[i], y), at[i+1]-at[i]-apart, in, canvas.Start, px, atlas.LeastPx)
		}
	}
	row([3]string{"number", "filed", "granted"}, y+headDown, headPx, canvas.SerifItalic, canvas.SerifItalic)
	y += columnTall
	for _, p := range of {
		row([3]string{p.Number, p.Filed, p.Granted}, y+down, px, canvas.SansBold, canvas.Sans)
		y += patentTall
	}
}

// pictures draws what somebody made: the picture that tells of it over whoever took that, then
// the objects held here, each of which leads to its page.
func (p *Painter) pictures(s *sheet, of application.MakerPage, r image.Rectangle) {
	parts := 0
	if of.Shows != "" {
		parts++
	}
	if len(of.Objects) > 0 {
		parts++
	}
	boxes := atlas.Grid(r, parts, 1, s.g.Makers.One.Aside)
	if of.Shows != "" {
		box := boxes[0]
		box.Min.Y = s.heading(box, of.Shows)
		s.Photographs(p.photographs, false, false, atlas.Shown{Key: ofTheirOwn + of.ID, Held: true, Box: s.picture(box, of.ShownBy, canvas.Sans, atlas.LeastPx), Otherwise: s.objectWithout})
	}
	if len(of.Objects) == 0 {
		return
	}
	box := boxes[parts-1]
	box.Min.Y = s.heading(box, "Objects held here")
	shown := make([]atlas.Shown, len(of.Objects))
	for i, b := range atlas.Grid(box, len(of.Objects), 1, 0) {
		o := of.Objects[i]
		shown[i] = atlas.Shown{Key: o.ID, Held: o.Held, Box: s.picture(b, o.Label, canvas.SansBold, atlas.AxisPx), Otherwise: s.objectWithout}
		s.Spot(b, OpenMade, i)
	}
	s.Photographs(p.photographs, false, false, shown...)
}

// picture draws the box of one with the words under it; it answers where the picture goes.
func (s *sheet) picture(r image.Rectangle, words string, in canvas.Style, px int) image.Rectangle {
	s.Panel(r, 0, oneEdge, theme.White, theme.Black)
	photo := r.Inset(oneInside)
	px = s.Fitting(words, photo.Dx(), in, px, atlas.LeastPx)
	lines := s.Broken(words, photo.Dx(), px, in)
	if len(lines) > most {
		s.Cut = append(s.Cut, words)
	}
	photo.Max.Y = r.Max.Y - oneFoot - (len(lines)-1)*labelStep + oneInside
	y := r.Max.Y - labelUp - (len(lines)-1)*labelStep
	for _, l := range lines {
		s.Label(l, image.Pt(r.Min.X+r.Dx()/2, y), photo.Dx(), px, in, canvas.Middle)
		y += labelStep
	}
	return photo
}

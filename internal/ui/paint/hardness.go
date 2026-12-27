package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"scribarium/internal/application"
	"scribarium/internal/ui/theme"
)

// Hardness draws the pencil leads by their grades, a bar as long as each is hard (FR-065).
func (p *Painter) Hardness(h worded.Head, of application.LeadsPage) atlas.Drawn {
	const (
		noteDown, notePx           = 48, 36
		grid, zero                 = 2, 4
		gridUp, markUp             = 8, 20
		gradeX, gradePx, gradeDown = 8, 48, 16
		saysX, saysDown, valueX    = 96, 14, 16
		half                       = 2
		toldPx, toldStep, toldMost = atlas.SmallPx, 52, 6
		dot, dotX, dotUp, careX    = 8, 16, 13, 44
		carePx, careStep           = atlas.KeyPx, 48
	)
	s, at := p.head(h), p.g.Science.Hardness
	x, room := at.Title.X, at.Title.Room
	s.Say(of.Title, image.Pt(x, at.Title.TitleY), atlas.LabelPx, canvas.SansBold, theme.Black, canvas.Start)
	s.Say(of.Note, image.Pt(x, at.Title.TitleY+noteDown), notePx, canvas.Sans, theme.Black, canvas.Start)

	bars := at.Bars
	foot := bars.Min.Y + at.Step*len(of.Bars)
	to := func(v float64) int { return bars.Min.X + int(v/of.Scale.To*float64(bars.Dx())) }
	for i, m := range of.Scale.Marks {
		width, col := grid, theme.Grid
		if i == 0 {
			width, col = zero, theme.Black
		}
		s.Fill(image.Rect(to(m.At)-width/half, bars.Min.Y-gridUp, to(m.At)+width/half, foot), col)
		s.Say(m.Label, image.Pt(to(m.At), bars.Min.Y-markUp), atlas.AppNamePx, canvas.Sans, theme.Black, canvas.Middle)
	}
	for i, b := range of.Bars {
		top := bars.Min.Y + at.Step*i
		mid := top + at.Step/half
		s.Panel(image.Rect(bars.Min.X, top+at.Inset, to(b.Hardness), top+at.Step-at.Inset), 0, zero, theme.Bar, theme.Black)
		s.Haloed(b.Value, image.Pt(to(b.Hardness)+valueX, mid+saysDown), atlas.SmallPx, canvas.SansBold, canvas.Start)
		s.Say(b.Grade, image.Pt(x+gradeX, mid+gradeDown), gradePx, canvas.SansBold, theme.Black, canvas.Start)
		s.Label(b.Says, image.Pt(x+saysX, mid+saysDown), bars.Min.X-x-saysX, atlas.LeastPx, canvas.Sans, canvas.Start)
		s.Ruled(x, x+room, top+at.Step)
	}
	if of.Astray > 0 {
		s.astray(of, image.Rect(x, bars.Min.Y+at.Step*(of.Astray-1), x+room, bars.Min.Y+at.Step*(of.Astray+1)), to(of.Bars[of.Astray-1].Hardness))
	}

	y := s.Para(of.Told, image.Pt(x, foot+at.Told), room, toldMost, toldPx, toldStep) + at.Bar
	s.Barred(image.Rect(x, y, x+room, y+atlas.HeadBar), of.Care)
	y += atlas.HeadBar + at.Care
	for _, words := range of.Cares {
		s.Disc(float64(x+dotX), float64(y-dotUp), dot, theme.Black)
		y = s.Para(words, image.Pt(x+careX, y), room-careX, at.Lines, carePx, careStep) + at.Between
	}
	if y-careStep > p.g.End() {
		s.Cut = append(s.Cut, of.Care)
	}
	var own []atlas.Button
	for i, name := range of.Ways {
		own = append(own, atlas.Button{Label: name, Act: FollowLeads, At: i})
	}
	s.Footed(own, false, "")
	return s.Finish(h)
}

// astray draws a box round two leads that stand against the order of their grades and says so to
// the right of the longer bar, which ends at x.
func (s *sheet) astray(of application.LeadsPage, r image.Rectangle, x int) {
	const (
		out, in, width    = 10, 2, 6
		after, air, under = 140, 20, 8
		px, step, most    = atlas.KeyPx, 48, 2
		wideDown          = 12
		tallUp            = 8
	)
	box := image.Rect(r.Min.X-out, r.Min.Y+in, r.Max.X+out, r.Max.Y-in)
	s.Fill(image.Rect(x+after-air, box.Min.Y+under, r.Max.X, box.Max.Y-under), theme.White)
	s.Outline(box, width, theme.Black)
	y := r.Min.Y + r.Dy()/2 - tallUp
	if s.g.Wide() {
		y = r.Min.Y + r.Dy()/2 + wideDown
		if len(s.Broken(of.AstraySays, r.Max.X-x-after-air, px, canvas.Sans)) > 1 {
			y -= step / 2
		}
	}
	s.Para(of.AstraySays, image.Pt(x+after, y), r.Max.X-x-after-air, most, px, step)
}

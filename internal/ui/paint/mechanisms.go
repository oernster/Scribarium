package paint

import (
	"fmt"
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"scribarium/internal/application"
	"scribarium/internal/ui/layout"
	"scribarium/internal/ui/theme"
)

// What a tap on the pages of this subject asks for.
const (
	OpenMechanism   = MechanismsActs + iota // the mechanism's place among all
	FollowMechanism                         // the link's place on the page
)

// Mechanisms draws all of them, group by group (FR-030).
func (p *Painter) Mechanisms(h worded.Head, of application.MechanismsPage) atlas.Drawn {
	s := p.head(h)
	counts := make([]int, len(of.Groups))
	for i, g := range of.Groups {
		counts[i] = len(g.Of)
	}
	for i, at := range s.g.MechanismGroups(counts) {
		if len(at.Cards) == 0 {
			continue
		}
		s.Barred(at.Bar, of.Groups[i].Name)
		for n, c := range at.Cards {
			s.mechanismCard(c, of.Groups[i].Of[n])
		}
	}
	m := s.g.Mechanisms
	s.Label(of.Note, image.Pt(s.g.Width/2, m.NoteY), m.List.Dx(), atlas.AxisPx, canvas.Sans, canvas.Middle)
	return s.Finish(h)
}

// mechanismCard draws one of them: its drawing, its name and whether it goes by stages.
func (s *sheet) mechanismCard(at layout.MechanismCard, of application.MechanismCard) {
	const edge, step, under, inside, most = 3, 36, 6, 6, 2
	s.Panel(at.Box, 0, edge, theme.White, theme.Black)
	s.drawnSmall(of, at.Art)
	room, a := at.Name.Room, canvas.Start
	if at.Middle {
		room, a = room-inside, canvas.Middle
	}
	lines, px := s.inLines(of.Name, room, atlas.AxisPx, most)
	y := at.Name.TitleY - (len(lines)-1)*step/2
	for _, l := range lines {
		s.Label(l, image.Pt(at.Name.X, y), at.Name.Room, px, canvas.SansBold, a)
		y += step
	}
	y += under
	if at.UnderY > 0 {
		y = at.UnderY
	}
	s.howDrawn(of.Stages, image.Pt(at.Name.X, y), at.Name.Room, a)
	s.Spot(at.Box, OpenMechanism, of.At)
}

// drawnSmall draws a mechanism alone in r.
func (s *sheet) drawnSmall(of application.MechanismCard, r image.Rectangle) {
	if of.Stages > 0 {
		s.smallWorks(of.Small, r)
		return
	}
	s.still(of.ID, r, asCard)
}

// inLines is a name in so many lines, smaller where it takes that.
func (s *sheet) inLines(words string, room, px, most int) ([]string, int) {
	for {
		lines, wide := s.Broken(words, room, px, canvas.SansBold), false
		for _, l := range lines {
			wide = wide || s.WidthOf(l, px, canvas.SansBold) > room
		}
		if len(lines) <= most && !wide {
			return lines, px
		}
		if px == atlas.LeastPx {
			s.Cut = append(s.Cut, words)
			return lines[:min(most, len(lines))], px
		}
		px--
	}
}

// howDrawn says in plain words whether a mechanism goes by stages.
func (s *sheet) howDrawn(stages int, at image.Point, room int, a canvas.Anchor) {
	const px, inside, up, tall = atlas.AppNamePx, 16, 32, 42
	if stages == 0 {
		s.Label("one drawing", at, room, px, canvas.Sans, a)
		return
	}
	words := fmt.Sprintf("%d stages", stages)
	wide := s.WidthOf(words, px, canvas.SansBold) + inside + inside
	if a == canvas.Middle {
		at.X -= wide / 2
	}
	s.Fill(image.Rect(at.X, at.Y-up, at.X+wide, at.Y-up+tall), theme.Black)
	s.Say(words, image.Pt(at.X+inside, at.Y), px, canvas.SansBold, theme.White, canvas.Start)
}

// mechanismsTile shows two ways of filling over a cut quill.
func (s *sheet) mechanismsTile(r image.Rectangle, of application.MechanismsTile) {
	const under = 4 // the first stands so far below the edge
	places := []image.Rectangle{share(r, 0, 0, hundred, 30).Add(image.Pt(0, under)), share(r, 0, 36, hundred, 66)}
	for i, w := range of.Drawn {
		s.smallWorks(w, places[i])
	}
	if of.Quill {
		s.still("cut_quill", share(r, 0, 68, hundred, hundred), asCard)
	}
}

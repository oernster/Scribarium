package paint

import (
	"fmt"
	"image"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"scribarium/internal/application"
)

// Mechanism draws one of them: its drawing with its parts named (FR-031), its stages one tap apart
// (FR-032) and what is told of it. says is what came of asking for its article.
func (p *Painter) Mechanism(h worded.Head, of application.MechanismPage, says string) atlas.Drawn {
	s, m := p.head(h), p.g.Mechanisms
	read, frame := m.ReadOnce, m.FrameOnce
	if of.Stages > 0 {
		read, frame = m.Read, m.Frame
	}
	s.Card(frame)
	s.itExplains(frame)
	if of.Stages > 0 {
		s.stageOf(of)
		s.Arrow(m.Earlier, -1, true, atlas.Move, -1)
		s.Arrow(m.Later, 1, true, atlas.Move, 1)
		const px = 48
		s.Label(fmt.Sprintf("Stage %d of %d", of.Stage, of.Stages), image.Pt(m.Stage.X, m.Stage.TitleY), m.Stage.Room, px, canvas.SansBold, canvas.Middle)
	} else if marks, on := s.still(of.ID, m.Still, asPage); marks != nil {
		s.marked(marks, on, m.Still, frame)
	} else {
		s.Word("no drawing", frame)
	}
	s.toldOfIt(of)
	s.ReadIt(read, says)
	return s.Finish(h)
}

// itExplains says under a drawing what it is (FR-034): on one line where that has room.
func (s *sheet) itExplains(frame image.Rectangle) {
	const up, step, side = 16, 36, 10
	lines, room := []string{strings.Join(application.ItExplains[:], " ")}, frame.Dx()-side-side
	if s.WidthOf(lines[0], atlas.LeastPx, canvas.Sans) > room {
		lines = application.ItExplains[:]
	}
	for i, l := range lines {
		y := frame.Max.Y - up - (len(lines)-1-i)*step
		s.Label(l, image.Pt(frame.Min.X+frame.Dx()/2, y), room, atlas.LeastPx, canvas.Sans, canvas.Middle)
	}
}

// waysOn are the names of the pages a mechanism leads to, each with its sort where two rows hold
// them so.
func (s *sheet) waysOn(of []application.Way, at atlas.Leads) []string {
	sorted, bare := make([]string, len(of)), make([]string, len(of))
	for i, w := range of {
		sorted[i], bare[i] = w.Sort+": "+w.Name, w.Name
	}
	const aSecond = 2 * atlas.LeadTall // more than one row more takes, less than two do
	if len(of) > 0 && s.Over(sorted[:1], at)-s.Over(sorted, at) > aSecond {
		return bare
	}
	return sorted
}

// toldOfIt draws the ways on, the name of the stage, what is said of it and as much of what is
// told of the mechanism as has room, all in the largest size that holds what must stand there.
func (s *sheet) toldOfIt(of application.MechanismPage) {
	const (
		largest, least = atlas.SmallPx, atlas.AxisPx
		titleStep      = 52
		over, caption  = 28, 56 // over a part that is shown larger; what its name takes
	)
	m := s.g.Mechanisms
	ways := s.waysOn(of.Also, m.Leads)
	s.LeadOn(ways, m.Leads, FollowMechanism)
	foot, y := s.Over(ways, m.Leads), m.Words.TitleY
	beside := of.Closer != nil && s.g.Wide()
	if beside {
		foot -= over + 2*m.CloserReach + caption
	}
	if of.Title != "" {
		for _, l := range s.Broken(of.Title, m.Words.Room, m.TitlePx, canvas.SansBold) {
			s.Label(l, image.Pt(m.Words.X, y), m.Words.Room, m.TitlePx, canvas.SansBold, canvas.Start)
			y += titleStep
		}
		y += titleStep / 6
	}
	var words []atlas.Said
	add := func(more ...string) []atlas.Said {
		all := words[:len(words):len(words)]
		for _, w := range more {
			all = append(all, atlas.Said{Words: w})
		}
		return all
	}
	words = add(of.Said...)
	told := of.Told
	if len(words) == 0 && len(told) > 0 { // something is told of every one
		words, told = add(told[0]...), told[1:]
	}
	flow, px := atlas.Flow{Beside: atlas.Column{X: m.Words.X, Room: m.Words.Room, TitleY: y}, Foot: foot}, largest
	must := words
	if beside && len(told) > 0 { // a page with little room for words has them smaller rather than fewer
		must = add(told[0]...)
	}
	for px > least && s.FlowEnd(must, flow, px) > foot {
		px--
	}
	for _, group := range told {
		if s.FlowEnd(add(group...), flow, px) > foot {
			break
		}
		words = add(group...)
	}
	end := y - titleStep
	if len(words) > 0 {
		end = s.Flowed(words, flow, px, px)
	}
	if beside {
		s.closerBeside(of.Closer, end+over)
	}
}

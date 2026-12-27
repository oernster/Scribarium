package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/writing"

	"scribarium/internal/application"
	"scribarium/internal/ui/theme"
)

// box draws a box to write in with its name and its buttons: there is one to clear it only where
// something is in it. n is the box.
func (p *Painter) box(s *sheet, at writing.Box, of application.EntryBox, n application.DeskBox) {
	const apart = 22
	end := s.Label(of.Label, at.Label, at.Clear.Min.X-at.Label.X, atlas.FigurePx, canvas.SansBold, canvas.Start)
	if of.Hint != "" {
		right := at.Type.Min.X
		if !of.Words.Empty() {
			right = at.Clear.Min.X
		}
		s.Shrunk(of.Hint, image.Pt(end+apart, at.Label.Y), right-end-apart-apart, canvas.Sans, canvas.Start, atlas.AxisPx, atlas.LeastPx)
	}
	s.Choice(at.Type, "Type", false, TypeBox, int(n))
	if !of.Words.Empty() {
		s.Choice(at.Clear, "Clear", false, ClearBox, int(n))
	}
	screens.Boxed(s.Canvas, at.Area, screens.ButtonEdge)
	at.Fill(s.Img, p.fonts, of.Words, at.Area)
}

// Rewritten draws part of a box again on a frame drawn before.
func (p *Painter) Rewritten(frame *image.RGBA, box writing.Box, w ink.Words, part image.Rectangle) {
	box.Fill(frame, p.fonts, w, part)
}

// Entering draws a pen, an ink or a paper being added or changed (FR-090, FR-094).
func (p *Painter) Entering(h worded.Head, of application.EntryPage) atlas.Drawn {
	const inside, signLeft, partsPx, most, step, lostEdge = 34, 50, 48, 3, 48, 10
	s, at := p.head(h), p.g.Entry(len(of.Boxes), of.Lost != "")
	if of.Lost != "" {
		s.Panel(at.Lost, 0, lostEdge, theme.White, theme.Black)
		mid := image.Pt((at.Lost.Min.X+at.Lost.Max.X)/2, at.Lost.Min.Y+at.Lost.Dy()/2+screens.LabelDrop(atlas.FigurePx))
		s.Shrunk(of.Lost, mid, at.Lost.Dx()-inside, canvas.SansBold, canvas.Middle, atlas.FigurePx, atlas.AxisPx)
	}
	for i, b := range of.Boxes {
		p.box(s, at.Boxes[i], b, application.DeskBox(i))
	}
	s.Label("Kind", image.Pt(at.Kind.X, at.Kind.TitleY), at.Kind.Room, atlas.FigurePx, canvas.SansBold, canvas.Start)
	s.Card(at.KindBox)
	in := image.Rect(at.KindBox.Min.X+inside, at.KindBox.Min.Y+inside/2, at.KindBox.Max.X-inside-signLeft, at.KindBox.Max.Y-inside/2)
	s.inBox(of.Kind, in, handInLine, partsPx, canvas.SansBold)
	s.opens(image.Pt(at.KindBox.Max.X-signLeft, at.KindBox.Min.Y+at.KindBox.Dy()/2))
	s.Spot(at.KindBox, ChooseKind, 0)
	s.Para(of.HowKind, image.Pt(at.How.X, at.How.TitleY), at.How.Room, most, atlas.KeyPx, step)
	s.Label(of.SinceLabel, image.Pt(at.Since.X, at.Since.TitleY), at.Since.Room, atlas.FigurePx, canvas.SansBold, canvas.Start)
	for i, part := range of.Since {
		s.Arrow(at.Earlier[i], -1, true, movesSince[i], -1)
		s.Arrow(at.Later[i], 1, true, movesSince[i], 1)
		between := image.Rect(at.Earlier[i].Max.X, at.Earlier[i].Min.Y, at.Later[i].Min.X, at.Later[i].Max.Y)
		mid := image.Pt((between.Min.X+between.Max.X)/2, between.Min.Y+between.Dy()/2+screens.LabelDrop(atlas.FigurePx))
		s.Shrunk(part, mid, between.Dx(), canvas.SansBold, canvas.Middle, atlas.FigurePx, atlas.AxisPx)
	}
	if of.Lost == "" {
		s.Para(of.Says, image.Pt(at.Says.X, at.Says.TitleY), at.Says.Room, most, atlas.KeyPx, step)
	}
	s.Pressed(s.g.Along(2), atlas.Button{Label: of.Keeps, Act: SaveThing}, atlas.Button{Label: of.Drops, Act: LeaveEntry})
	return s.Finish(h)
}

// DeskKinds draws the kinds a thing may be said to be, a group at a time, with a box for the
// reader's own words (FR-090).
func (p *Painter) DeskKinds(h worded.Head, of application.KindsPage) atlas.Drawn {
	s, at := p.head(h), p.g.MyDesk.Kinds
	for i, g := range of.Groups {
		s.Choice(at.Of(len(of.Groups))[i], g, i == of.Group, SeeKinds, i)
	}
	for i, k := range of.Kinds {
		s.Choice(at.Kinds[i], k, i == of.Chosen, TakeKind, i)
	}
	p.box(s, at.Own, of.Own, application.KindBox)
	s.Pressed(s.g.Along(2), atlas.Button{Label: "Use it", Act: UseKind}, atlas.Button{Label: "Back", Act: LeaveKind})
	return s.Finish(h)
}

// TypedWords draws the keyboard with what is typed for a box.
func (p *Painter) TypedWords(h worded.Head, of application.WordsPage) atlas.Drawn {
	const most = 2
	s, at := p.head(h), p.g.MyDesk.Words
	keys.Typed(s.Canvas, at.Typed, of.Typed, atlas.ReadPx)
	s.Passage(of.Says, image.Pt(at.Says.X, at.Says.TitleY), at.Says.Room, most)
	keys.Draw(s.Canvas, at.Keys)
	for i, k := range at.Keys {
		s.Spot(k.Box, DeskKey, i)
	}
	s.Pressed(s.g.Along(2), atlas.Button{Label: "Use it", Act: PutTyped}, atlas.Button{Label: "Back", Act: LeaveTyping})
	return s.Finish(h)
}

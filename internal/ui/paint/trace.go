package paint

import (
	"image"
	"math"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/scrawl"
	"remarkablepro-common/ui/screens"

	"scribarium/internal/application"
	"scribarium/internal/ui/layout"
	"scribarium/internal/ui/theme"
)

// How the lines of what is written now and of what is kept are drawn: told apart by their width too.
var (
	traceNow  = traced{theme.Now, 7, 11}
	traceKept = traced{theme.Kept, 3, 5}
)

// traced is a line on the chart with its width there and in the key.
type traced struct {
	hue         theme.Hue
	wide, keyed float64
}

func lineOf(c application.TraceColumn) traced {
	if c.Kept {
		return traceKept
	}
	return traceNow
}

// Tracing draws the page a pen is measured on, with what is written in its box (FR-100).
func (p *Painter) Tracing(h worded.Head, of application.TracePage, written ink.Words) atlas.Drawn {
	const introStep, whyStep, staysStep, howStep, wordsStep = 52, 52, 46, 48, 42
	const air, apart = 14, 60
	s, at := p.head(h), p.g.Laboratory.Trace
	screens.Boxed(s.Canvas, at.Box, screens.ButtonEdge)
	p.TraceInk(s.Img, written, at.Box)
	told := p.g.Told(len(of.Buttons), of.Asks != "", len(of.Rows), len(of.Columns) > 0 && of.Columns[len(of.Columns)-1].Name != "")
	if of.Asks != "" {
		s.Label(of.Asks, image.Pt(told.Asks.X, told.Asks.TitleY), told.Asks.Room, atlas.SmallPx, canvas.SansBold, canvas.Start)
	}
	for i, b := range of.Buttons {
		s.Choice(told.Buttons[i], b.Label, false, TraceDoes, int(b.Does))
	}
	s.columns(of, told)
	y := told.Rows.TitleY
	for _, one := range of.Intro {
		y = s.Para(one, image.Pt(told.Rows.X, y+labTitlePx+air), told.Rows.Room, labLines, atlas.SmallPx, introStep)
	}
	charted := of.Chart.Title != ""
	if charted {
		s.tracedChart(of, told.Chart)
	} else if of.Why != "" {
		if y = s.Para(of.Why, image.Pt(told.Why.X, told.Why.TitleY), told.Why.Room, labLines, atlas.SmallPx, whyStep); p.g.Wide() {
			y = 0 // it is on the other side of the page
		}
	}
	words := told.Words
	words.TitleY = told.Under(charted, y)
	y = s.stays(of, words, staysStep) + air
	if len(of.How) > 0 {
		s.Say("How it is worked out", image.Pt(words.X, y), labTitlePx, canvas.SansBold, theme.Black, canvas.Start)
		y += howStep
		x := words.X
		for i, one := range of.How {
			if i > 0 && told.How {
				x, y = words.X, y+howStep
			}
			x = apart + s.Label(one, image.Pt(x, y), words.X+words.Room-x, atlas.SmallPx, canvas.Sans, canvas.Start)
		}
		y += howStep
	}
	if s.Para(of.Granted, image.Pt(words.X, y), words.Room, labLines, labWordPx, wordsStep)-wordsStep > s.g.End() {
		s.Cut = append(s.Cut, of.Granted)
	}
	s.ways(of.Others)
	return s.Finish(h)
}

// stays says what becomes of what is written, in bold letters where something could not be done; it
// answers the baseline of a line after it.
func (s *sheet) stays(of application.TracePage, at atlas.Column, step int) int {
	if !of.Failed {
		return s.Para(of.Stays, image.Pt(at.X, at.TitleY), at.Room, labLines, labTitlePx, step)
	}
	lines := s.Broken(of.Stays, at.Room, labTitlePx, canvas.SansBold)
	for i, l := range lines {
		s.Say(l, image.Pt(at.X, at.TitleY+step*i), labTitlePx, canvas.SansBold, theme.Warned, canvas.Start)
	}
	return at.TitleY + step*len(lines)
}

// TraceInk draws part of what is written in the box again, with its label over it.
func (p *Painter) TraceInk(frame *image.RGBA, w ink.Words, part image.Rectangle) {
	at := p.g.Laboratory.Trace
	at.Write.Fill(frame, p.fonts, w, part)
	if part = part.Intersect(at.Box); part.Min.Y <= at.Label.Y && !part.Empty() {
		canvas.Over(p.fonts, frame.SubImage(part).(*image.RGBA)).StyledText(application.WriteHere, at.Label.X, at.Label.Y, labWordPx, canvas.Sans, theme.Black, canvas.Start)
	}
}

// columns draws the figures of what is written now and of what is kept beside each other, each with
// its line of the chart by its name.
func (s *sheet) columns(of application.TracePage, at layout.Traced) {
	const under, rule, aside, keyLong, keyGap, keyUp = 16, 2, 14, 74, 16, 12
	last := len(of.Columns) - 1
	end := func(k int) int { return at.Rows.X + at.Rows.Room - at.Apart*(last-k) }
	for k, c := range of.Columns {
		if c.Name == "" {
			continue
		}
		s.Say(c.Name, image.Pt(end(k), at.Heads), labTitlePx, canvas.SansBold, theme.Black, canvas.End)
		x, y, as := float64(end(k)-s.WidthOf(c.Name, labTitlePx, canvas.SansBold)-keyGap), float64(at.Heads-keyUp), lineOf(c)
		s.Line(x-keyLong, y, x, y, as.keyed, as.hue)
	}
	for i, r := range of.Rows {
		y := at.Rows.TitleY + at.Step*i
		x := s.Label(r.Label, image.Pt(at.Rows.X, y), at.Rows.Room, at.Px, canvas.Sans, canvas.Start)
		if at.Notes && r.Note != "" {
			s.Say(r.Note, image.Pt(x+aside, y), atlas.LeastPx, canvas.Sans, theme.Black, canvas.Start)
		}
		for k, c := range of.Columns {
			s.Shrunk(c.Told[i], image.Pt(end(k), y), at.Apart-aside, canvas.SansBold, canvas.End, at.Px, atlas.LeastPx)
		}
		s.Fill(image.Rect(at.Rows.X, y+under-rule/2, at.Rows.X+at.Rows.Room, y+under+rule/2), theme.Grid)
	}
}

// tracedChart draws the pressure against the time the pen was down, a line for each stroke.
func (s *sheet) tracedChart(of application.TracePage, at layout.Chart) {
	c := s.scales(of.Chart, at)
	for _, one := range of.Columns {
		as := lineOf(one)
		for _, stroke := range one.Lines {
			for _, bar := range c.ribbon(stroke, as.wide) {
				s.Fill(bar, as.hue)
			}
		}
	}
	s.Outline(c.box, chartFrame, theme.Black)
}

// span is from the highest to the lowest place of a line in one column of the page.
type span struct{ top, foot float64 }

func (a span) with(top, foot float64) span { return span{min(a.top, top), max(a.foot, foot)} }

// ribbon is a stroke drawn with a round pen so many pixels wide, as a bar for each column of the
// page. A stroke has one pressure at a time, so there are never more bars than columns however many
// points were read. A point alone is no line.
func (c *plotted) ribbon(of points, wide float64) (bars []image.Rectangle) {
	if len(of) < 2 {
		return nil
	}
	const middle = .5 // of a pixel
	first := int(c.at(of[0])[0])
	line := make([]span, int(c.at(of[len(of)-1])[0])-first+1)
	for i := range line {
		line[i] = span{math.Inf(1), math.Inf(-1)}
	}
	for i := 1; i < len(of); i++ {
		a, b := c.at(of[i-1]), c.at(of[i])
		for x := int(a[0]); x <= int(b[0]); x++ {
			from, to := max(a[0], float64(x)), min(b[0], float64(x+1))
			y0, y1 := a[1], b[1]
			if b[0] > a[0] {
				slope := (b[1] - a[1]) / (b[0] - a[0])
				y0, y1 = a[1]+(from-a[0])*slope, a[1]+(to-a[0])*slope
			}
			line[x-first] = line[x-first].with(min(y0, y1), max(y0, y1))
		}
	}
	half := wide / 2
	reach := int(half)
	for x := -reach; x < len(line)+reach; x++ {
		all := span{math.Inf(1), math.Inf(-1)}
		for d := -reach; d <= reach; d++ {
			if at := x + d; at >= 0 && at < len(line) {
				up := math.Sqrt(half*half - float64(d*d))
				all = all.with(line[at].top-up, line[at].foot+up)
			}
		}
		bars = append(bars, image.Rect(first+x, int(all.top+middle), first+x+1, int(all.foot+middle)))
	}
	return bars
}

// traceCard draws a word by hand over how hard a pen pressed as it was written.
func (s *sheet) traceCard(r image.Rectangle) {
	const (
		word                    = "ink"
		wide, tall, letter      = .8, .42, 22 // of the box; the units a letter is high
		base, rise              = .46, .33
		wordWide, line, foot    = 7, 5, 4
		lift                    = 8
		firm, soft              = .45, .16 // how soon it presses; how much that changes
		turns, start, reachUsed = 9, .04, .94
	)
	strokes, long := scrawl.Lines(word)
	w, h, x, y := float64(r.Dx()), float64(r.Dy()), float64(r.Min.X), float64(r.Min.Y)
	scale := min(w*wide/long, h*tall/letter)
	left := x + (w-long*scale)/2
	all, gone := 0., 0.
	for _, one := range strokes {
		all += lengthAlong(one)
	}
	ground := y + h - foot
	for _, one := range strokes {
		one = finer(one)
		var ink, press points
		part, own := 0., lengthAlong(one)
		for i, p := range one {
			if i > 0 {
				part += math.Hypot(p[0]-one[i-1][0], p[1]-one[i-1][1])
			}
			ink = append(ink, [2]float64{left + p[0]*scale, y + h*base + p[1]*scale})
			if own > 0 {
				u := part / own
				push := math.Pow(math.Sin(math.Pi*min(1, start+u*reachUsed)), firm) * (1 + soft*math.Sin((gone+part)/all*turns))
				press = append(press, [2]float64{x + w*(gone+part)/all, ground - lift - h*rise*push})
			}
		}
		if own == 0 {
			s.Disc(ink[0][0], ink[0][1], wordWide/2, theme.Black)
			continue
		}
		screens.Strokes(s.Canvas, theme.Black, wordWide, ink)
		screens.Strokes(s.Canvas, theme.Now, line, press)
		gone += own
	}
	s.Line(x, ground, x+w, ground, line, theme.Black)
}

// finer is a line with more places on it, so that what follows it can bend between its ends.
func finer(of points) (out points) {
	const parts = 8
	for i := 1; i < len(of); i++ {
		a, b := of[i-1], of[i]
		for n := range parts {
			k := float64(n) / parts
			out = append(out, [2]float64{a[0] + (b[0]-a[0])*k, a[1] + (b[1]-a[1])*k})
		}
	}
	return append(out, of[len(of)-1])
}

// lengthAlong is how long a line is.
func lengthAlong(of points) (long float64) {
	for i := 1; i < len(of); i++ {
		long += math.Hypot(of[i][0]-of[i-1][0], of[i][1]-of[i-1][1])
	}
	return long
}

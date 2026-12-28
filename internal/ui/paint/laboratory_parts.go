package paint

import (
	"image"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"scribarium/internal/application"
	"scribarium/internal/ui/layout"
	"scribarium/internal/ui/theme"
)

// The sizes of what is told on the page of an experiment.
const (
	labTitlePx  = 36
	labWordPx   = atlas.AxisPx
	labStep     = 42
	labIdealGap = 43
	labLines    = 6 // the most of any passage
)

// experiment draws what the page of every experiment has beside its drawing: the settings, the
// results with where the formula stops holding, what they stand on, the chart and the ways on
// (FR-071).
func (s *sheet) experiment(of application.ExperimentPage, at layout.Experiment) {
	const under = 16 // the closest a rule may come to what is under the results
	for i, r := range at.Settings {
		one := of.Settings[i]
		s.Stepper(r, one.Stepper, atlas.Asks{Act: StepLess, At: int(one.Knob)}, atlas.Asks{Act: StepMore, At: int(one.Knob)})
	}
	foot := at.Rows.TitleY + at.Step*len(of.Rows)
	px := atlas.SmallPx
	if at.Along {
		px = min(at.Px, atlas.LabelPx)
	}
	if of.Refusal.Is() {
		s.refused(of.Refusal, at)
	} else {
		s.Rows(of.Rows, at.Rows, at.Rows.TitleY, at.Step, foot+under, px)
		s.chart(of.Chart, at.Chart)
	}
	if at.Warning.Room > 0 {
		s.warned(of.Warning, at.Warning, at.Grounds.TitleY-warnedStep)
	}
	y := s.grounds(of.Grounds, at)
	if at.Ideal.Room == 0 {
		at.Ideal = atlas.Column{X: at.Grounds.X, Room: at.Grounds.Room, TitleY: y + at.Ideal.TitleY}
		y = s.Para(of.Ideal, image.Pt(at.Ideal.X, at.Ideal.TitleY), at.Ideal.Room, labLines, labWordPx, labIdealGap)
	} else {
		s.Para(of.Ideal, image.Pt(at.Ideal.X, at.Ideal.TitleY), at.Ideal.Room, labLines, labWordPx, labIdealGap)
	}
	if at.Warning.Room == 0 && of.Warning.Words != "" {
		s.warned(of.Warning, atlas.Column{X: at.Grounds.X, Room: at.Grounds.Room, TitleY: y + under/2}, s.g.End())
	}
	if last := y - labStep; last > s.g.End() {
		s.Cut = append(s.Cut, "what is under the results")
	}
	s.Pressed(s.g.Laboratory.Buttons, append(waysTo(of.Others), atlas.Button{Label: "Reset", Act: ResetExperiment})...)
}

// waysTo are the buttons to other experiments.
func waysTo(others []application.LaboratoryView) (out []atlas.Button) {
	for _, o := range others {
		out = append(out, atlas.Button{Label: o.Name(), Act: SeeExperiment, At: int(o)})
	}
	return out
}

// refused says that there is no answer in the place of the figures and why in that of the chart.
func (s *sheet) refused(of application.Refusal, at layout.Experiment) {
	const widePx, tallPx, step, apart = 66, 76, 58, 30
	px := tallPx
	if s.g.Wide() {
		px = widePx
	}
	s.Label(of.Head, image.Pt(at.Rows.X, at.Rows.TitleY), at.Rows.Room, px, canvas.SansBold, canvas.Start)
	y := at.Says.TitleY
	for _, one := range of.Says {
		y = s.Para(one, image.Pt(at.Says.X, y), at.Says.Room, labLines, atlas.LongPx, step) + apart
	}
}

// warnedStep is between the lines of a warning.
const warnedStep = 46

// warned says where a formula stops holding, in red and bold where that is now, in as many lines as
// there is room for, the last on foot at the lowest.
func (s *sheet) warned(of application.Warning, at atlas.Column, foot int) {
	style, col := canvas.Sans, theme.Black
	if of.Now {
		style, col = canvas.SansBold, theme.Warned
	}
	px := labTitlePx
	lines := s.Broken(of.Words, at.Room, px, style)
	for at.TitleY+warnedStep*(len(lines)-1) > foot && px > labWordPx {
		px--
		lines = s.Broken(of.Words, at.Room, px, style)
	}
	if at.TitleY+warnedStep*(len(lines)-1) > foot {
		s.Cut = append(s.Cut, of.Words)
	}
	for i, l := range lines {
		s.Say(l, image.Pt(at.X, at.TitleY+warnedStep*i), px, style, col, canvas.Start)
	}
}

// grounds draws the formulas, what their letters are and what is taken for granted; it answers
// the baseline of a line after them.
func (s *sheet) grounds(of application.Grounds, at layout.Experiment) int {
	const (
		first, apart, air = 50, 56, 12 // to the first formula, between two of a line and after a line of them
		granted           = 44
	)
	x, y, room := at.Grounds.X, at.Grounds.TitleY, at.Grounds.Room
	s.Say("Formula", image.Pt(x, y), labTitlePx, canvas.SansBold, theme.Black, canvas.Start)
	y += first
	for _, line := range of.Formulas {
		from := x
		for i, one := range line {
			if i > 0 && !at.Along {
				from, y = x, y+at.Px+air
			}
			from = apart + s.Label(one, image.Pt(from, y), x+room-from, at.Px, canvas.Sans, canvas.Start)
		}
		y += at.Px + air
	}
	y = s.Para(of.Letters, image.Pt(x, y), room, labLines, labWordPx, labStep) + air
	s.Say("Taken for granted", image.Pt(x, y), labTitlePx, canvas.SansBold, theme.Black, canvas.Start)
	return s.Para(of.Granted, image.Pt(x, y+granted), room, labLines, labWordPx, labStep)
}

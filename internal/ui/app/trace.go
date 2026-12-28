package app

import (
	"image"

	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/writing"

	"scribarium/internal/application"
)

// traceBox is the one box of the page a pen is measured on, as the shared ones are written in.
type traceBox struct {
	desk    *application.Desk
	painter Painter
	leaves  *bool // whether another screen takes the place of the page
}

func (b traceBox) Boxes() []writing.Box {
	return []writing.Box{b.painter.Geometry().Laboratory.Trace.Write}
}

func (b traceBox) Words(int) ink.Words          { return b.desk.TraceInk() }
func (b traceBox) Put(_ int, w ink.Words)       { b.desk.WriteTrace(w) }
func (b traceBox) Jot(int) *notebook.Notebook   { return b.desk.Kit().Jot(b.desk.TraceInk().Strokes) }
func (b traceBox) Keep() (says bool)            { return b.desk.Measure() }
func (b traceBox) Wrote(_ int, nib surface.Nib) { b.desk.Traced(nib) }

func (b traceBox) Takes(_ int, nib surface.Nib) bool { return b.desk.TracesInk(nib) }

func (b traceBox) Draw(frame *image.RGBA, _ int, w ink.Words, part image.Rectangle) {
	b.painter.TraceInk(frame, w, part)
}

// Reads has the pen followed while the page shows. What was written is gone once another page or
// screen takes its place, though not where the same page is drawn again (FR-101).
func (b traceBox) Reads(on bool) {
	b.desk.FollowPen(on)
	switch {
	case on:
		*b.leaves = false
		area := b.Boxes()[0].Area
		b.desk.FitTrace(float64(area.Dx()), float64(area.Dy()))
	case *b.leaves || !b.desk.OnTrace():
		b.desk.LeaveTrace()
	}
}

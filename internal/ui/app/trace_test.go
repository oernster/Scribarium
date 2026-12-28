package app

import (
	"image"
	"strings"
	"testing"
	"time"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/atlas"

	"scribarium/internal/application"
	"scribarium/internal/ui/layout"
	"scribarium/internal/ui/paint"
)

func (p drawn) Tracing(h worded.Head, of application.TracePage, written ink.Words) atlas.Drawn {
	var told, buttons []string
	for _, c := range of.Columns {
		told = append(told, c.Name+" "+strings.Join(c.Told, ", "))
	}
	for _, b := range of.Buttons {
		buttons = append(buttons, b.Label)
	}
	return p.Said(p.Painter.Tracing(h, of, written), "trace: %d strokes; %s; [%s]; %s", len(written.Strokes), strings.Join(told, "; "), strings.Join(buttons, "|"), of.Asks)
}

// TraceInk is drawn beside the frame, which says what was drawn whole.
func (p drawn) TraceInk(frame *image.RGBA, w ink.Words, part image.Rectangle) {
	p.Painter.TraceInk(image.NewRGBA(frame.Rect), w, part)
}

// atTrace is the app on the page a pen is measured on, with what its marker reads of two touches.
func atTrace(t *testing.T) *rig {
	t.Helper()
	r := newRig(t)
	line := []surface.Reading{{Count: 100}, {When: 10 * time.Millisecond, X: 0.1, Count: 300}, {When: 20 * time.Millisecond, X: 0.2, Count: 200}}
	r.own.Marker.Reads = map[int][]surface.Reading{1: line, 2: line}
	r.start()
	r.Sees("front")
	r.Does(atlas.Open, len(application.Subjects)-2)
	r.Sees("laboratory: 8")
	r.Does(paint.SeeExperiment, int(application.PenTrace))
	r.Sees("trace: 0 strokes; ; []; ")
	return r
}

// signs draws a line in the box and has the page say what came of it.
func (r *rig) signs(touch int, parts ...string) {
	r.T.Helper()
	r.line(layout.For(r.Screen.Layout()).Laboratory.Trace.Write.Area, surface.Nib{Pressure: 1, Touch: touch})
	r.again(parts...)
}

// FR-100, FR-101: what is written is measured, kept when asked and deleted once that is answered.
func TestATraceIsMeasured(t *testing.T) {
	t.Parallel()
	r := atTrace(t)
	does := func(act application.TraceAct, parts ...string) {
		t.Helper()
		r.Does(paint.TraceDoes, int(act))
		r.Sees(parts...)
	}
	r.signs(1, "trace: 1 strokes; "+" 36 mm, 0.02 s, 1,797 mm/s, 100, 3, 300; [Clear|Keep]")
	r.line(layout.For(r.Screen.Layout()).Laboratory.Trace.Write.Area, surface.Nib{Rubber: true, Touch: 2})
	r.again("trace: 1 strokes")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("trace: 1 strokes", "36 mm")
	does(application.KeepsTrace, "Now 36 mm", "Kept 36 mm", "[Clear|Delete the kept one]")
	does(application.ClearsTrace, "trace: 0 strokes; Kept 36 mm")
	r.signs(2, "trace: 1 strokes; Now 36 mm", "[Clear|Keep in its place|Delete the kept one]")
	does(application.AsksTrace, "Delete the kept one?")
	does(application.HoldsTrace, "Keep in its place")
	does(application.AsksTrace, "Delete the kept one?")
	does(application.DropsTrace, "[Clear|Keep]")
}

// FR-101: the page alone reads the pen; once it is left, nothing of what was written is anywhere.
func TestATraceIsGone(t *testing.T) {
	t.Parallel()
	for name, leaves := range map[string]func(*rig){
		"another experiment": func(r *rig) { r.Does(paint.SeeExperiment, int(application.AgedPaper)); r.Sees("aged") },
		"the search":         func(r *rig) { r.Does(atlas.Go, atlas.NavFind); r.Sees("find") },
		"the front page":     func(r *rig) { r.Does(atlas.Go, atlas.NavContents); r.Sees("front") },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := atTrace(t)
			r.signs(1, "trace: 1 strokes")
			leaves(r)
			if name == "the search" {
				r.Does(atlas.Back, 0)
			} else {
				if name == "the front page" {
					r.Does(atlas.Open, len(application.Subjects)-2)
					r.Sees("laboratory")
				}
				r.Does(paint.SeeExperiment, int(application.PenTrace))
			}
			r.Sees("trace: 0 strokes; ; []; ")
			r.Does(atlas.Go, atlas.NavContents)
			r.Sees("front")
			r.Menu(atlas.MenuClose)
			commonkit.Stopped(t, r.Done)
			if r.own.Marker.Follows || len(r.own.Trace.State) > 0 {
				t.Errorf("the pen is read: %v; %d strokes are kept", r.own.Marker.Follows, len(r.own.Trace.State))
			}
		})
	}
}

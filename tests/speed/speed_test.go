// Package speed times the pages; it holds no checks (TESTING.md says how to run
// it on the tablet).
package speed

import (
	"fmt"
	"image"
	"log"
	"testing"
	"time"

	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/infrastructure/qtfb"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"scribarium/internal/application"
	"scribarium/internal/domain/desk"
	"scribarium/internal/infrastructure/packed"
	"scribarium/internal/ui/layout"
	"scribarium/internal/ui/paint"
	"scribarium/internal/ui/shot"
	"scribarium/testkit"
)

// page is one screen: how it is come to and how it is drawn.
type page struct {
	name string
	to   func()
	draw func(*paint.Painter) atlas.Drawn
}

// anObject is one whose photograph is large; besideIt stands beside it.
const anObject, besideIt = "cleveland-museum-of-art-1971-168", "rijksmuseum-ng-698-10"

var pictures = atlas.Pictures{Read: packed.Picture, Log: log.Default()}

// afresh is p with every photograph still to be read.
func afresh(p *paint.Painter) *paint.Painter { return p.Showing(pictures) }

// long is a marker that read about as much as is measured, in strokes of a second.
type long struct{}

func (long) Follow(bool) {}
func (long) Traced(touch int) (out []surface.Reading) {
	const rate, swing = 480, 400
	for i := range rate {
		out = append(out, surface.Reading{When: time.Duration(touch)*time.Second + time.Duration(i)*time.Second/rate, X: float64(i) / rate, Count: (i * i) % swing * surface.MostCount / swing})
	}
	return out
}

// traced has as much measured beside as much that was kept.
func traced(d *application.Desk) {
	const strokes = 120
	d.SeeExperiment(application.PenTrace)
	writes := func() {
		for touch := range strokes {
			d.WriteTrace(ink.Words{Strokes: []ink.Stroke{ink.Drawn(ink.Ballpoint, ink.Black, []ink.Point{{X: 10, Y: 10, W: 3}, {X: 900, Y: 300, W: 3}})}})
			d.Traced(surface.Nib{Touch: touch})
		}
		d.Measure()
	}
	writes()
	d.TraceTap(application.KeepsTrace)
	d.TraceTap(application.ClearsTrace)
	writes()
}

// NFR-SPEED-001: from a tap to the frame handed to AppLoad.
func BenchmarkPages(b *testing.B) {
	fonts, err := canvas.NewFonts()
	if err != nil {
		b.Fatal(err)
	}
	own := shot.Sample()
	own.Marker = long{}
	d := application.Open(testkit.Sources(), own, shots.Nowhere[application.Page]{}, &shots.Notebooks{}, log.Default())
	theMechanism := func(p *paint.Painter) atlas.Drawn { return p.Mechanism(d.Head(), d.TheMechanism(), "") }
	still := "" // the last that does not go by stages, if there is one
	for _, m := range d.Mechanisms.All() {
		if d.Mechanisms.Drawing(m.ID) == nil || still == "" {
			still = m.ID
		}
	}
	pages := []page{
		{"front", func() {}, func(p *paint.Painter) atlas.Drawn { return p.Front(d.TheFront()) }},
		{"front, the first time", func() {}, func(p *paint.Painter) atlas.Drawn { return afresh(p).Front(d.TheFront()) }},
		{"collection", func() { d.Show(application.Collection) }, func(p *paint.Painter) atlas.Drawn { return p.Collection(d.Head(), d.TheCollection()) }},
		{"collection, the first time", func() {}, func(p *paint.Painter) atlas.Drawn { return afresh(p).Collection(d.Head(), d.TheCollection()) }},
		{"family, the first time", func() { d.SeeFamily("tools-of-the-desk") }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Family(d.Head(), d.TheFamily()) }},
		{"kind, the first time", func() { d.SeeKind("quill") }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Kind(d.Head(), d.TheKind(), "") }},
		{"objects, the first time", func() { d.SeeObjects(application.EveryObject) }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Objects(d.Head(), d.TheObjects(), 0) }},
		{"choices", func() { d.StartChoosing() }, func(p *paint.Painter) atlas.Drawn { return p.ChooseObjects(d.Head(), d.TheChoices(), 0) }},
		{"mechanisms", func() { d.Show(application.Mechanisms) }, func(p *paint.Painter) atlas.Drawn { return p.Mechanisms(d.Head(), d.TheMechanisms()) }},
		{"mechanism, stage 4", func() { d.SeeMechanism("piston_filler"); d.Move(3) }, theMechanism},
		{"mechanism, resonance", func() { d.SeeMechanism("electromagnetic_resonance"); d.Move(1) }, theMechanism},
		{"mechanism, a still", func() { d.SeeMechanism(still) }, theMechanism},
		{"object", func() { d.SeeObject(anObject) }, func(p *paint.Painter) atlas.Drawn { return p.Object(d.Head(), d.TheObject()) }},
		{"object, the first time", func() {}, func(p *paint.Painter) atlas.Drawn { return afresh(p).Object(d.Head(), d.TheObject()) }},
		{"pick, the first time", func() { d.StartCompare() }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Pick(d.Head(), d.ThePick(), 0) }},
		{"compare", func() { d.PickedObject(besideIt) }, func(p *paint.Painter) atlas.Drawn { return p.Compare(d.Head(), d.TheCompare(application.NothingAsked)) }},
		{"compare, the first time", func() {}, func(p *paint.Painter) atlas.Drawn {
			return afresh(p).Compare(d.Head(), d.TheCompare(application.NothingAsked))
		}},
		{"where they were made", func() { d.SeeLandAt(0) }, func(p *paint.Painter) atlas.Drawn {
			return p.Where(d.Head(), d.TheWhere(p.Geometry().Collection.Where.Rooms()), 0)
		}},
		{"makers", func() { d.Show(application.Makers) }, func(p *paint.Painter) atlas.Drawn { return p.Makers(d.Head(), d.TheMakers(), 0) }},
		{"makers, the first time", func() {}, func(p *paint.Painter) atlas.Drawn { return afresh(p).Makers(d.Head(), d.TheMakers(), 0) }},
		{"lookup", d.LookUpPaper, func(p *paint.Painter) atlas.Drawn { return p.Lookup(d.Head(), d.TheLookup(), 0) }},
		{"lookup, countries", d.ChooseCountry, func(p *paint.Painter) atlas.Drawn { return p.Countries(d.Head(), d.TheCountries()) }},
		{"looked, the first time", func() { d.SeeMaker("whatman") }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Looked(d.Head(), d.TheLooked(), "") }},
		{"maker, the first time", func() { d.SeeMaker("gray") }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Maker(d.Head(), d.TheMaker(), "") }},
		{"timeline", func() { d.Show(application.Timeline) }, func(p *paint.Painter) atlas.Drawn { return p.Timeline(d.Head(), d.TheTimeline(), 0) }},
		{"moment", func() { d.SeeMoment("loud-patents-a-rolling-ball-pen") }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Moment(d.Head(), d.TheMoment(), "") }},
		{"inks", func() { d.Show(application.Inks) }, func(p *paint.Painter) atlas.Drawn { return p.Inks(d.Head(), d.TheInks(), 0) }},
		{"inks, the first time", func() {}, func(p *paint.Painter) atlas.Drawn { return afresh(p).Inks(d.Head(), d.TheInks(), 0) }},
		{"ink", func() { d.SeeInk("iron-gall") }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Ink(d.Head(), d.TheInk(), "") }},
		{"surfaces", func() { d.Show(application.Surfaces) }, func(p *paint.Painter) atlas.Drawn { return p.Surfaces(d.Head(), d.TheSurfaces(), 0) }},
		{"surfaces, the first time", func() {}, func(p *paint.Painter) atlas.Drawn { return afresh(p).Surfaces(d.Head(), d.TheSurfaces(), 0) }},
		{"surface", func() { d.SeeSurface("papyrus") }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Surface(d.Head(), d.TheSurface(), "") }},
		{"science", func() { d.Show(application.Science) }, func(p *paint.Painter) atlas.Drawn { return p.Science(d.Head(), d.TheScience(), 0) }},
		{"science, page 2", func() { d.Show(application.Science) }, func(p *paint.Painter) atlas.Drawn { return p.Science(d.Head(), d.TheScience(), 1) }},
		{"principle", func() { d.SeePrinciple("capillary-rise") }, func(p *paint.Painter) atlas.Drawn { return p.Principle(d.Head(), d.ThePrinciple(), "") }},
		{"principle of words", func() { d.SeePrinciple("wetting") }, func(p *paint.Painter) atlas.Drawn { return p.Principle(d.Head(), d.ThePrinciple(), "") }},
		{"hardness", d.SeePencilGrades, func(p *paint.Painter) atlas.Drawn { return p.Hardness(d.Head(), d.TheLeads()) }},
		{"laboratory", func() { d.Show(application.Laboratory) }, func(p *paint.Painter) atlas.Drawn { return p.Laboratory(d.Head(), d.TheLaboratory()) }},
		{"capillary", func() { d.SeeExperiment(application.CapillaryRise) }, func(p *paint.Painter) atlas.Drawn { return p.Capillary(d.Head(), d.TheCapillary()) }},
		{"flow", func() { d.SeeExperiment(application.ChannelFlow) }, func(p *paint.Painter) atlas.Drawn { return p.Flow(d.Head(), d.TheFlow()) }},
		{"bending", func() { d.SeeExperiment(application.StripBending) }, func(p *paint.Painter) atlas.Drawn { return p.Bending(d.Head(), d.TheBending()) }},
		{"soaking", func() { d.SeeExperiment(application.InkSoaking) }, func(p *paint.Painter) atlas.Drawn { return p.Soaking(d.Head(), d.TheSoaking()) }},
		{"pressing", func() { d.SeeExperiment(application.PressureDrag) }, func(p *paint.Painter) atlas.Drawn { return p.Pressing(d.Head(), d.ThePressing()) }},
		{"colour", func() { d.SeeExperiment(application.DepthOfColour) }, func(p *paint.Painter) atlas.Drawn { return p.Colour(d.Head(), d.TheColour()) }},
		{"aged paper", func() { d.SeeExperiment(application.AgedPaper) }, func(p *paint.Painter) atlas.Drawn { return p.Aged(d.Head(), d.TheAged()) }},
		{"trace, two of two minutes", func() { traced(d) }, func(p *paint.Painter) atlas.Drawn { return p.Tracing(d.Head(), d.TheTrace(), d.TraceInk()) }},
		{"my desk, sessions", func() { d.Show(application.MyDesk) }, func(p *paint.Painter) atlas.Drawn { return p.MyDesk(d.Head(), d.TheDesk(), 0) }},
		{"my desk, pens", func() { d.SeeMyThings(desk.Pen) }, func(p *paint.Painter) atlas.Drawn { return p.MyDesk(d.Head(), d.TheDesk(), 0) }},
		{"my desk, adding", func() { d.AddThing(desk.Pen) }, func(p *paint.Painter) atlas.Drawn { return p.Entering(d.Head(), d.TheEntry()) }},
	}
	size := image.Pt(layout.Portrait.Width, layout.Portrait.Height)
	frame := make([]byte, qtfb.Bytes(size))
	for _, page := range pages {
		page.to()
		for turn, g := range map[qtfb.Turn]layout.Geometry{qtfb.TurnNone: layout.Portrait, qtfb.TurnLeft: layout.Landscape} {
			p := paint.New(g, fonts, screens.About{}).Showing(pictures)
			b.Run(fmt.Sprintf("%s/%s", page.name, g.Layout), func(b *testing.B) {
				for b.Loop() {
					if err := qtfb.Pack(frame, page.draw(p).Frame, size, turn); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}

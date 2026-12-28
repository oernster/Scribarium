package app

import (
	"fmt"
	"slices"
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"

	"scribarium/internal/application"
	"scribarium/internal/domain/moments"
	"scribarium/internal/ui/paint"
	"scribarium/testkit"
)

func (p drawn) Timeline(h worded.Head, of application.TimelinePage, page int) atlas.Drawn {
	return p.Said(p.Painter.Timeline(h, of, page), "timeline: %d moments, page %d, by event %t", len(of.Rows), page, of.ByEvent)
}

func (p drawn) Moment(h worded.Head, of application.MomentPage, says string) atlas.Drawn {
	return p.Said(p.Painter.Moment(h, of, says), "moment: %s", h.Title)
}

// FR-001, FR-008, FR-040, FR-041: the subject opens from its tile and turns its pages; a tap on a
// line lists its moments, which stay when the tablet is turned; the arrows of a moment go round
// those listed; a second tap on the line lists them all.
func TestTheTimelineOpens(t *testing.T) {
	t.Parallel()
	const part = "Africa"
	past := testkit.Sources().Moments
	line := slices.Index(moments.Regions, part)
	some := past.Where(func(m *moments.Moment) bool { return m.Region == part })
	every, few := fmt.Sprintf("timeline: %d moments, ", len(past.All())), fmt.Sprintf("timeline: %d moments, ", len(some))
	r := opened(t, application.Timeline)
	r.Sees(every + "page 0, by event false")
	r.Does(atlas.Turn, 1)
	r.Sees(every + "page 1, ")
	r.Does(paint.ChooseLine, line)
	r.Sees(few)
	r.Screen.Turn(t, surface.Landscape)
	r.Sees(few)
	r.Does(paint.OpenMoment, past.Place(some[0].ID))
	r.Sees("moment: " + some[0].Label)
	r.Does(atlas.Move, -1)
	r.Sees("moment: " + some[len(some)-1].Label)
	r.Does(atlas.Move, 1)
	r.Sees("moment: " + some[0].Label)
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees(few)
	r.Does(paint.ChooseLine, line)
	r.Sees(every)
	r.Does(paint.LayOut, paint.ByEvent)
	r.Sees(every, "by event true")
	r.Does(paint.LayOut, paint.ByPlace)
	r.Sees(every, "by event false")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-042, FR-043: a moment near in time opens from another; the last cuneiform, which has two
// dates, leads to the stylus by a tap.
func TestAMomentLeadsOn(t *testing.T) {
	t.Parallel()
	const stylus = 0
	past := testkit.Sources().Moments
	last := past.One("the-last-cuneiform")
	r := opened(t, application.Timeline)
	r.Sees("timeline: ")
	r.Does(atlas.Turn, 1)
	r.Sees("timeline: ")
	r.Does(paint.OpenMoment, past.Place(last.ID)-1)
	r.Sees("moment: " + past.All()[past.Place(last.ID)-1].Label)
	r.Does(paint.OpenMoment, past.Place(last.ID))
	r.Sees("moment: " + last.Label)
	r.Does(paint.FollowMoment, stylus)
	r.Sees("kind reed-stylus")
}

// FR-041: the list stays at the dates it was turned to when its lines change.
func TestTheDatesStayWhenTheLinesChange(t *testing.T) {
	t.Parallel()
	const europe = 0
	r := opened(t, application.Timeline)
	r.DatesStay(paint.OpenMoment,
		atlaskit.Retimed{Act: paint.LayOut, At: paint.ByEvent, All: true, Say: "by event true"}, atlaskit.Retimed{Act: paint.LayOut, At: paint.ByPlace, All: true, Say: "by event false"},
		atlaskit.Retimed{Act: paint.ChooseLine, At: europe, Say: "timeline: "}, atlaskit.Retimed{Act: paint.ChooseLine, At: europe, All: true, Say: "timeline: "},
	)
}

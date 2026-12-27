package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"scribarium/internal/application"
	"scribarium/internal/ui/layout"
)

// What a tap on an object's page or on the objects side by side asks for.
const (
	CompareIt     = ObjectActs + iota // the object showing
	ObjectLeadsOn                     // the place among the pages it leads to
	TapBeside                         // the one in this place
	AddBeside                         // one more
	ChangeBeside                      // which one another takes the place of
	TakeOneOut                        // which one goes
	BackToBeside                      // out of a question
	PickIt                            // the place among those to pick from
)

// titled is a size of an object's own name.
type titled struct{ px, step int }

// objectSet is how one object's page is set so that all of it has room.
type objectSet struct {
	layout.ObjectAt
	title  titled
	name   []string
	record atlas.Column
	as     atlas.Set
	told   atlas.Flow
}

// Object draws one object (FR-026).
func (p *Painter) Object(h worded.Head, of application.ObjectPage) atlas.Drawn {
	const noticePx = 40
	s, at := p.head(h), p.g.Object
	set := s.objectSet(of, s.Over(of.Also, at.Leads))
	s.Card(set.Box)
	s.Photographs(p.photographs, false, false, atlas.Shown{Key: of.ID, Held: of.Held, Box: set.Photo, Otherwise: s.objectWithout})
	y := set.Name.TitleY
	for _, l := range set.name {
		s.Label(l, image.Pt(set.Name.X, y), set.Name.Room, set.title.px, canvas.SansBold, canvas.Start)
		y += set.title.step
	}
	if of.Notice != "" { // under its name (FR-027)
		s.Tag(of.Notice, image.Pt(set.Name.X, y), noticePx)
	}
	s.Record(of.Rows, set.record, at.Names, set.as)
	s.Told(of.Words, 1, set.told, layout.ObjectPx, layout.LeastPx)
	s.LeadOn(of.Also, at.Leads, ObjectLeadsOn)
	s.Footed([]atlas.Button{{Label: "Compare", Act: CompareIt}}, false, "")
	return s.Controls(h, atlas.Contents, atlas.ToList)
}

func (s *sheet) objectWithout(r image.Rectangle) { s.Without(application.NoPhotograph, "none", r) }

// objectSet is the largest photograph with the largest letters that leave room for the whole
// record and the first of the words.
func (s *sheet) objectSet(of application.ObjectPage, foot int) (set objectSet) {
	const wordsDown, ruleUp = 22, 30 // from where a row more would stand to the words; from there up to the last rule
	at := s.g.Object
	for _, set.ObjectAt = range at.At {
		for _, least := range []int{layout.ObjectPx, layout.LeastPx} {
			for _, set.title = range []titled{{48, 58}, {40, 48}, {34, 42}} {
				set.name = s.Broken(of.Name, set.Name.Room, set.title.px, canvas.SansBold)
				set.record = set.Name
				set.record.TitleY += len(set.name)*set.title.step + at.Down
				if of.Notice != "" {
					set.record.TitleY += set.title.step
				}
				for _, set.as = range at.Sizes {
					end := s.RecordEnd(of.Rows, set.record, at.Names, set.as)
					set.told = atlas.Flow{Beside: set.Words, Foot: foot}
					set.told.Beside.TitleY = max(set.Words.TitleY, end+wordsDown)
					if len(of.Words) == 0 {
						end -= ruleUp
					} else {
						end = s.FlowEnd([]atlas.Said{{Words: of.Words[0]}}, set.told, least)
					}
					if end <= foot {
						return set
					}
				}
			}
		}
	}
	s.Cut = append(s.Cut, "the record of "+of.ID)
	return set
}

package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"scribarium/internal/application"
)

// Objects draws a page of the objects by date, the one with the object last looked at where page
// is less than nought (FR-023, FR-025).
func (p *Painter) Objects(h worded.Head, of application.ObjectsPage, page int) atlas.Drawn {
	s := p.head(h)
	list := atlas.Collected{Many: len(of.Of), First: of.First, Said: of.Said, None: of.None}
	p.Collected(s.Sheet, list, page, atlas.CollectedActs{Choose: ToChoose, Clear: ClearChoices}, p.photographs, func(r image.Rectangle, i int) atlas.Shown {
		c := of.Of[i]
		s.Spot(r, CollectionObject, c.At)
		return atlas.Shown{Key: c.ID, Held: true, Box: s.Exhibit(r, c.Exhibit)}
	})
	return s.Finish(h)
}

// chooseHeadings stand over the choices.
var chooseHeadings = [application.Parts]string{
	application.ByFamily: "Family, by how the mark is made", application.ByRegion: "Part of the world",
	application.ByCentury: "Century it was made in", application.ByMuseum: "Museum",
}

// ChooseObjects draws what the objects are chosen by; the pages after the first are all the
// museums (FR-024).
func (p *Painter) ChooseObjects(h worded.Head, of application.ChoosePage, page int) atlas.Drawn {
	const (
		words                 = "Any of the choices under one heading will do; each heading chosen has to fit."
		wordsPx, step, linesM = 36, 46, 2
	)
	s, at := p.head(h), p.g.Collection.Choose
	museums := of.Of[application.ByMuseum]
	if page > 0 {
		turn := atlas.PlaceIn(len(museums), len(at.Every.Of), page-1, 0)
		s.Options(chooseHeadings[application.ByMuseum], at.Every, museums[turn.From:turn.To], ChooseMuseum)
		s.Turning(atlas.Place{Page: turn.Page + 1, Pages: turn.Pages + 1}, atlas.Button{Label: of.Show, Act: CollectionList, At: int(application.TheChosen)})
		return s.toList(h)
	}
	for part, places := range at.Of {
		room := len(places.Of)
		if application.Part(part) == application.ByMuseum && len(museums) > room {
			room--
			s.Option(places.Of[room], worded.Option{Name: of.All, Count: worded.NoCount, At: 1}, atlas.Turn)
		}
		s.Options(chooseHeadings[part], places, worded.Few(of.Of[part], room), ChooseFamily+atlas.Act(part))
	}
	s.Para(words, image.Pt(at.Words.X, at.Words.TitleY), at.Words.Room, linesM, wordsPx, step)
	strip := s.g.Along(2)
	s.Pressed(strip, atlas.Button{Label: atlas.ClearAll, Act: ClearChoices}, atlas.Button{Label: of.Show, Act: CollectionList, At: int(application.TheChosen), On: true})
	return s.toList(h)
}

// toList finishes a page that a list leads to, whose second control goes back to it.
func (s *sheet) toList(h worded.Head) atlas.Drawn {
	return s.Controls(h, atlas.Contents, atlas.ToList)
}

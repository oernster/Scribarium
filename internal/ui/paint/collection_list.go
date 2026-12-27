package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"scribarium/internal/application"
)

const clearAll = "Clear all"

// Objects draws a page of the objects by date, the one with the object last looked at where page
// is less than nought (FR-023, FR-025).
func (p *Painter) Objects(h worded.Head, of application.ObjectsPage, page int) atlas.Drawn {
	const (
		noneLines       = 8
		saidPx, step    = atlas.AxisPx, 42
		saidLines, over = 3, 14
	)
	s := p.head(h)
	if of.None != "" {
		at := s.g.Collection.None
		s.Para(of.None, image.Pt(at.X, at.TitleY), at.Room, noneLines, atlas.ReadPx, atlas.TitlePx)
		s.Pressed(s.g.Along(2), atlas.Button{Label: "Change the choices", Act: ToChoose}, atlas.Button{Label: clearAll, Act: ClearChoices})
		return s.Finish(h)
	}
	foot := 0
	if of.Said != "" {
		x, room := s.g.Across()
		foot = over + step*len(s.Broken(of.Said, room, saidPx, canvas.Sans))
		s.Para(of.Said, image.Pt(x, s.g.End()-foot+over+saidPx), room, saidLines, saidPx, step)
	}
	at := s.g.ObjectCards(foot)
	turn := atlas.PlaceIn(len(of.Of), len(at), page, of.First)
	var photos []atlas.Shown
	for i, c := range of.Of[turn.From:turn.To] {
		photos = append(photos, atlas.Shown{Key: c.ID, Held: true, Box: s.Exhibit(at[i], c.Exhibit)})
		s.Spot(at[i], CollectionObject, c.At)
	}
	s.Photographs(p.photographs, true, false, photos...)
	s.Turning(turn, atlas.Button{Label: chooseLabel, Act: ToChoose})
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
	s.Pressed(strip, atlas.Button{Label: clearAll, Act: ClearChoices}, atlas.Button{Label: of.Show, Act: CollectionList, At: int(application.TheChosen), On: true})
	return s.toList(h)
}

// toList finishes a page that a list leads to, whose second control goes back to it.
func (s *sheet) toList(h worded.Head) atlas.Drawn {
	return s.Controls(h, atlas.Contents, atlas.ToList)
}

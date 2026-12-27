package application

import (
	"cmp"
	"slices"
	"unicode/utf8"

	"scribarium/internal/domain/collection"
)

// FrontPage is what the front page shows: the object of the day and what the drawings on its
// tiles are made of, each photograph by the ID of what it is of.
type FrontPage struct {
	Day              DayTile
	Under            []string // the line of each of Subjects, in their order
	Objects, Faces   [3]string
	Written, Writing [2]string // the inks and the surfaces
	Years            []int     // those of every moment, below 0 before our era
	Mechanisms       MechanismsTile
}

// TheFront is the front page.
func (d *Desk) TheFront() FrontPage {
	of := FrontPage{
		Day: d.objectOfTheDay(), Mechanisms: d.mechanismsTile(),
		Objects: [3]string{"cleveland-museum-of-art-1942-232", "norsk-folkemuseum-nf-1914-0455", "rijksmuseum-ng-698-10"},
		Faces:   [3]string{"braille", "gray", "conte"},
		Written: [2]string{"fountain-pen", "vermilion"}, Writing: [2]string{"papyrus", "ostracon"},
	}
	under := d.under()
	for _, s := range Subjects {
		of.Under = append(of.Under, under[s])
	}
	for _, m := range d.Moments.All() {
		of.Years = append(of.Years, m.Year)
	}
	return of
}

// DayTile is the object of the day as the front page shows it, with the first sentence its
// museum has of it. Its ID is empty where no object has all it takes.
type DayTile struct{ ID, Name, Date, Museum, Told string }

// DayHeading stands over it.
const DayHeading = "Object of the day"

// The sentence told of it may have so many letters: fewer say too little, more are cut.
const (
	leastTold = 40
	mostTold  = 190
)

// forADay reports whether an object has all its place there takes: a strong photograph and a
// first sentence that fits.
func forADay(o *collection.Object) bool {
	if !o.Strong || o.Picture == nil || o.Words == nil {
		return false
	}
	n := utf8.RuneCountInString(o.Words.Sentences[0])
	return n >= leastTold && n <= mostTold
}

// objectOfTheDay goes by the date alone, so it stays all day and changes at midnight (FR-019).
func (d *Desk) objectOfTheDay() DayTile {
	of := d.Collection.Objects.Where(forADay)
	if len(of) == 0 {
		return DayTile{}
	}
	// By their IDs: a date mended in the data does not change the order of the days.
	slices.SortFunc(of, func(p, q *collection.Object) int { return cmp.Compare(p.ID, q.ID) })
	o := of[d.own.Today().Turn(len(of))]
	return DayTile{ID: o.ID, Name: o.Name, Date: or(o.Date, NotKnown), Museum: or(o.Museum, NotKnown), Told: o.Words.Sentences[0]}
}

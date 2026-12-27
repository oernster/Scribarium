package application

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/dates"

	"scribarium/internal/domain/makers"
	"scribarium/internal/domain/moments"
)

// The sorts of event that are a day of a patent (FR-044).
const (
	filed   = "patent filed"
	granted = "patent granted"
)

// PatentDay is one of a patent's two days: its name, the day as its source has it and what that
// day is.
type PatentDay struct{ Name, When, What string }

// OneTold is the words of one source. From names it; empty where every word of its place has one
// source, which the page's credit names. Date is the one that source gives, empty but where two
// differ (FR-043).
type OneTold struct{ Date, Words, From string }

// MomentPage is one moment (FR-042).
type MomentPage struct {
	Date, Sort, Place string
	// Days are those of a patent, filed and granted; none for another sort of event.
	Days []PatentDay
	Told []OneTold
	// TwoDates says that two sources give different ones, each with its words in Told.
	TwoDates bool
	// Key is the ID its photograph is kept under, empty for none; Caption stands under it.
	Key, Caption string
	// Stands is said over the line of time, on which it stands at Year among all the Years.
	Stands  string
	Pace    dates.Pace
	Year    int
	Years   []int
	Near    []atlas.Happened // the moments about it in time, the nearest first
	Also    []string         // what it leads to
	Article bool             // there is one to read
}

// TheMoment is that page.
func (d *Desk) TheMoment() MomentPage {
	m := d.moment()
	years := d.momentYears()
	page := MomentPage{
		Date: or(m.Date, NotKnown), Sort: m.Sort, Place: or(m.Place, NotKnown), Days: d.patentDays(m), TwoDates: m.Other != nil,
		Stands: fmt.Sprintf("Where it stands among the %d moments held here", len(years)), Pace: drawnPace.Holding(years), Year: m.Year, Years: years,
		Near: d.momentsNear(m), Also: d.waysFromMoment(m).Names(), Article: m.Article != "",
	}
	of := m.Words
	if m.Other != nil {
		of = append(slices.Clone(of), m.Other.Words)
	}
	page.Told = toldBy(of)
	if m.Other != nil {
		for i := range m.Words {
			page.Told[i].Date = m.Date
		}
		page.Told[len(m.Words)].Date = m.Other.Date
	}
	if m.Picture != nil {
		page.Key, page.Caption = m.ID, m.Shows
	}
	return page
}

// toldBy are some words, those of each source with its name where there are more than one.
func toldBy(of []cited.Words) (out []OneTold) {
	for _, w := range of {
		one := OneTold{Words: strings.Join(w.Sentences, " ")}
		if len(of) > 1 {
			one.From = w.From.Name
		}
		out = append(out, one)
	}
	return out
}

// patentOf is the patent a moment is about: the one of its makers' that was filed or granted in
// its year; nil where none or more than one was.
func (d *Desk) patentOf(m *moments.Moment) *makers.Patent {
	var found []makers.Patent
	for _, id := range m.Makers {
		for _, p := range d.Makers.One(id).Patents {
			day := p.Granted
			if m.Sort == filed {
				day = p.Filed
			}
			if strings.HasSuffix(day, " "+strconv.Itoa(m.Year)) {
				found = append(found, p)
			}
		}
	}
	if len(found) != 1 || m.Sort != filed && m.Sort != granted {
		return nil
	}
	return &found[0]
}

// patentDays are the two days of a patent, each apart from the other (FR-044). Where the patent
// itself is not held the moment's own date is one of them.
func (d *Desk) patentDays(m *moments.Moment) []PatentDay {
	var asked, given string
	switch p := d.patentOf(m); {
	case p != nil:
		asked, given = p.Filed, p.Granted
	case m.Sort == filed:
		asked = m.Date
	case m.Sort == granted:
		given = m.Date
	default:
		return nil
	}
	// what is the day, else the year for a date with nothing finer.
	what := func(when, is string) string {
		if when != "" && !strings.Contains(when, " ") {
			return "the year " + is
		}
		return "the day " + is
	}
	return []PatentDay{
		{"Filed", or(asked, NotKnown), what(asked, "it was asked for")},
		{"Granted", or(given, NotKnown), what(given, "it was given")},
	}
}

// What stands over a patent's days and under them.
const (
	TwoPatentDays = "A patent has two dates"
	NoInvention   = "Neither is the day of the invention."
	TwoDates      = "Two sources give two dates"
)

// momentsNear are the other moments, the nearest in the order first.
func (d *Desk) momentsNear(m *moments.Moment) (rows []atlas.Happened) {
	at, all := d.Moments.Place(m.ID), d.Moments.All()
	for i := range all {
		if i != at {
			rows = append(rows, d.happened(&all[i]))
		}
	}
	far := func(r atlas.Happened) int { return max(r.At-at, at-r.At) }
	slices.SortStableFunc(rows, func(a, b atlas.Happened) int { return cmp.Compare(far(a), far(b)) })
	return rows
}

// momentCredit names whose the words, the days and the picture are.
func (d *Desk) momentCredit(m *moments.Moment) string {
	c := new(crediting).words(m.Words...)
	if m.Other != nil {
		c.words(m.Other.Words)
	}
	p := d.patentOf(m)
	switch {
	case p != nil && m.Picture != nil && strings.Contains(m.Picture.File, digitsOf(p.Number)):
		c.said("Days and drawing: patent " + p.Number + ", " + m.Picture.Licence)
	default:
		if p != nil {
			c.said("Days: patent " + p.Number + ", " + openLicence)
		}
		c.picture("Picture", m.Picture)
	}
	return c.line()
}

// digitsOf are those of a patent's number, by which the files of its drawings are called.
func digitsOf(number string) string {
	return strings.Map(func(r rune) rune {
		if r < '0' || r > '9' {
			return -1
		}
		return r
	}, number)
}

// waysFromMoment are the people a moment is about, the kinds of instrument and how they work,
// where they all work one way.
func (d *Desk) waysFromMoment(m *moments.Moment) (out atlas.Ways) {
	for _, id := range m.Makers {
		out = append(out, atlas.Way{Name: d.Makers.One(id).Name, See: func() { d.SeeMaker(id) }})
	}
	var works []string
	for _, id := range m.Kinds {
		k := d.Collection.Kinds.One(id)
		out = append(out, d.wayToKind(k))
		works = append(works, k.Mechanisms...)
	}
	slices.Sort(works)
	if works = slices.Compact(works); len(works) == 1 {
		out = append(out, atlas.Way{Name: "How it works", See: func() { d.SeeMechanism(works[0]) }})
	}
	return out
}

// FollowMoment goes where way i of the moment showing leads.
func (d *Desk) FollowMoment(i int) { d.waysFromMoment(d.moment())[i].See() }

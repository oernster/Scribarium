// Package desk is what the reader keeps of their own (FR-090, FR-091): their pens, inks and
// papers with the sessions they wrote with them. Nothing here is checked against what the app
// knows.
package desk

import (
	"slices"

	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/ink"
)

// Sort is which of the three a thing is. What is kept has its number, so a new one goes at the
// end.
type Sort int

const (
	Pen Sort = iota
	Ink
	Paper
	Sorts // how many there are
)

// Kind is what a thing is said to be: the ID and the name of a kind the app holds, else the
// reader's own words for it. The zero one is not said.
type Kind struct {
	ID, Name string
	Own      ink.Words
}

// Thing is a pen, an ink or a paper of the reader's. N tells it from every other there has been;
// 0 is one not kept yet. Its words are typed or written by hand. Gone is one that was deleted
// while sessions still name it: nothing but its name and its kind is left.
type Thing struct {
	N                int
	Sort             Sort
	Name, Maker, Tip ink.Words
	Kind             Kind
	Since            dates.Date
	Gone             bool
}

// Number, Numbered and On are what a journal asks of its entries.
func (t Thing) Number() int { return t.N }

func (t Thing) Numbered(n int) Thing {
	t.N = n
	return t
}

func (t Thing) On() dates.Date { return t.Since }

// Left is what stays of a thing that is deleted.
func (t Thing) Left() Thing {
	return Thing{N: t.N, Sort: t.Sort, Name: t.Name, Kind: t.Kind, Since: t.Since, Gone: true}
}

// Valid reports whether t could have been entered.
func (t Thing) Valid() bool { return t.N > 0 && t.Sort >= 0 && t.Sort < Sorts && dated(t.Since) }

// dated reports whether a date is one of the calendar.
func dated(d dates.Date) bool { return d == d.AddDays(0) && d.Year > 0 }

// Quality is something said of how a session wrote. What is kept has its number, as a sort has.
type Quality int

const (
	Flow Quality = iota
	Feel
	Feather // how far the ink spread in the paper
	Stars
	Qualities
)

// Most is how many may be chosen from for it; 0 is always "not said".
func (q Quality) Most() int { return [Qualities]int{Flow: 4, Feel: 4, Feather: 3, Stars: 5}[q] }

// Session is one the reader wrote down: the number of the thing used of each sort, 0 for none, the
// day and what was chosen of each quality, from 1. Its sample is a notebook of its number.
type Session struct {
	N    int
	Used [Sorts]int
	Date dates.Date
	Said [Qualities]int
}

func (s Session) Number() int { return s.N }

func (s Session) Numbered(n int) Session {
	s.N = n
	return s
}

func (s Session) On() dates.Date { return s.Date }

// Saying is s with a quality said to be n; what was said already is taken back.
func (s Session) Saying(q Quality, n int) Session {
	if s.Said[q] == n {
		n = 0
	}
	s.Said[q] = min(max(n, 0), q.Most())
	return s
}

// Using is s with the thing of a number for its sort, 0 for none.
func (s Session) Using(of Sort, n int) Session {
	s.Used[of] = n
	return s
}

// Valid reports whether s could have been entered.
func (s Session) Valid() bool {
	for q, n := range s.Said {
		if n < 0 || n > Quality(q).Most() {
			return false
		}
	}
	return s.N > 0 && slices.Min(s.Used[:]) >= 0 && dated(s.Date)
}

// With are the sessions a thing was used in, in their order.
func With(of []Session, thing int) (out []Session) {
	for _, s := range of {
		if slices.Contains(s.Used[:], thing) {
			out = append(out, s)
		}
	}
	return out
}

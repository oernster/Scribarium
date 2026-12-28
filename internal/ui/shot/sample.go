package shot

import (
	"errors"
	"time"

	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/scrawl"

	"scribarium/internal/application"
	"scribarium/internal/domain/desk"
)

// Where words are written in a box and what of a page a line of it takes.
const (
	inBoxX, inBoxY = 40, 138
	left           = 70
	first, line    = 180, 92 // as the paper is ruled
	noteLine       = 122
)

// today is the day of the pictures.
var today = dates.Date{Year: 2026, Month: time.December, Day: 26}

// writes has something written by hand on a clean page.
func writes(with func(*notebook.Notebook)) []ink.Stroke {
	n := notebook.NewKit(nil, func(notebook.Tools) {}, nil).Open("", notebook.Place{Read: func() (ink.Book, error) { return ink.NewBook(), nil }})
	with(n)
	return n.Strokes()
}

// byHand is a name as the reader wrote it in its box.
func byHand(words string) ink.Words {
	return ink.Words{Strokes: writes(func(n *notebook.Notebook) { scrawl.Says(n, words, inBoxX, inBoxY) })}
}

// page is a notebook with words on the lines of its first page.
func page(hue ink.Hue, step int, words ...string) ink.Book {
	b := ink.NewBook()
	b.Pages[0].Layers[0].Strokes = writes(func(n *notebook.Notebook) {
		n.Take(n.Tools().WithHue(hue))
		for i, w := range words {
			scrawl.Says(n, w, left, float64(first+i*step))
		}
	})
	return b
}

// The things of the sample by their numbers.
const (
	fountain = iota + 1
	glass
	pencil
	dip
	blueBlack
	green
	purple
	cream
	card
	thin
)

// Sample is what a reader might keep: nobody's own, for the pictures of the screens.
func Sample() application.Own {
	since := func(m time.Month, day int) dates.Date { return dates.Date{Year: today.Year, Month: m, Day: day} }
	typed := func(words string) ink.Words { return ink.Words{Typed: words} }
	things := kept[desk.Thing]{
		{N: fountain, Name: byHand("blue fountain pen"), Tip: typed("steel nib, medium"), Kind: desk.Kind{ID: "fountain-pen", Name: "Fountain pen"}, Since: since(time.February, 3)},
		{N: glass, Name: byHand("green glass pen"), Tip: byHand("glass, fine"), Kind: desk.Kind{ID: "glass-pen", Name: "Glass pen"}, Since: since(time.April, 19)},
		{N: pencil, Name: byHand("school pencil"), Tip: typed("HB core"), Kind: desk.Kind{ID: "graphite-pencil", Name: "Pencil of graphite and clay"}, Since: since(time.March, 2)},
		{N: dip, Name: byHand("old dip pen"), Tip: typed("pointed nib"), Kind: desk.Kind{ID: "steel-dip-pen", Name: "Steel dip pen"}, Since: since(time.January, 11)},
		{N: blueBlack, Sort: desk.Ink, Name: byHand("blue black"), Since: since(time.January, 5)}, {N: green, Sort: desk.Ink, Name: byHand("dark green"), Since: since(time.January, 5)},
		{N: purple, Sort: desk.Ink, Name: byHand("purple"), Since: since(time.January, 5)}, {N: cream, Sort: desk.Paper, Name: byHand("cream pad"), Since: since(time.January, 5)},
		{N: card, Sort: desk.Paper, Name: byHand("smooth card"), Since: since(time.January, 5)}, {N: thin, Sort: desk.Paper, Name: byHand("thin notebook"), Since: since(time.January, 5)},
	}
	sessions := kept[desk.Session]{
		{N: 5, Used: [desk.Sorts]int{fountain, blueBlack, cream}, Date: since(time.May, 12), Said: [desk.Qualities]int{3, 3, 2, 4}},
		{N: 4, Used: [desk.Sorts]int{glass, green, card}, Date: since(time.May, 9), Said: [desk.Qualities]int{4, 4, 1, 5}},
		{N: 3, Used: [desk.Sorts]int{fountain, blueBlack, thin}, Date: since(time.May, 6), Said: [desk.Qualities]int{4, 3, 3, 2}},
		{N: 2, Used: [desk.Sorts]int{pencil, 0, thin}, Date: since(time.April, 28), Said: [desk.Qualities]int{3, 2, 1, 3}},
		{N: 1, Used: [desk.Sorts]int{fountain, purple, cream}, Date: since(time.April, 21), Said: [desk.Qualities]int{2, 3, 1, 0}},
	}
	return application.Own{Things: things, Sessions: sessions, Today: func() dates.Date { return today }, Trace: noTrace{}, Marker: marker{}, Samples: samples{
		5: page(ink.Blue, line, "the line stays even", "no blots on the cream pad", "it dries slowly"), 4: page(ink.Green, line, "it glides on the card"), 3: page(ink.Blue, line, "it spreads on thin paper"),
		2: page(ink.Black, line, "soft and dark on the bend"), 1: page(ink.Magenta, line, "dry on the first stroke"),
	}}
}

// nothing is what a new reader has, on a tablet with no room to keep more.
func nothing() application.Own {
	return application.Own{Things: full[desk.Thing]{}, Sessions: full[desk.Session]{}, Samples: samples{}, Today: func() dates.Date { return today }, Trace: noTrace{}, Marker: marker{}}
}

// full is empty and cannot be written.
type full[E any] struct{ kept[E] }

var errFull = errors.New("no room")

func (full[E]) Write([]E) error { return errFull }

// kept answers what it holds and keeps nothing.
type kept[E any] []E

func (k kept[E]) Read() ([]E, error) { return k, nil }
func (kept[E]) Write([]E) error      { return nil }
func (kept[E]) Highest() int         { return 0 }

// samples are the notebooks of the sample, by the numbers of its sessions.
type samples map[int]ink.Book

func (b samples) Read(n int) (ink.Book, error) { return b[n], nil }
func (samples) Write(int, ink.Book) error      { return nil }
func (samples) Remove(int) error               { return nil }
func (b samples) Highest() int                 { return len(b) }

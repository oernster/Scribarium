// Package testkit holds what the app's tests share: what is built in, read once, with the day
// of every test. Only test files may import it; the structural guard refuses it anywhere else.
package testkit

import (
	"image"
	"sync"
	"time"

	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"

	"scribarium/internal/application"
	"scribarium/internal/domain/desk"
	"scribarium/internal/domain/trace"
	"scribarium/internal/infrastructure/packed"
)

var loaded = sync.OnceValue(func() application.Sources {
	all, err := packed.Load()
	if err != nil {
		panic(err) // a build defect, which packed's own test names
	}
	return application.Sources(all)
})

// Sources are what is built in, read once.
func Sources() application.Sources { return loaded() }

// Today is the day of every test.
var Today = dates.Date{Year: 2026, Month: time.December, Day: 26}

// Own is what the reader keeps of their own, in memory, with the tablet's clock.
type Own struct {
	Things   Entries[desk.Thing]
	Sessions Entries[desk.Session]
	Samples  commonkit.Numbered
	Day      dates.Date
	Trace    commonkit.Kept[trace.Trace]
	Marker   Marker
}

// Marker is the pen's own device: what it reads of each touch, told only while it is followed.
type Marker struct {
	Follows bool
	Reads   map[int][]surface.Reading
}

func (m *Marker) Follow(on bool) { m.Follows = on }

// Traced is what it read of a touch.
func (m *Marker) Traced(touch int) []surface.Reading {
	if !m.Follows {
		return nil
	}
	return m.Reads[touch]
}

// Entries are those kept, with the highest number there has been.
type Entries[E any] struct {
	commonkit.Kept[[]E]
	Most int
}

// Highest is that number.
func (e *Entries[E]) Highest() int { return e.Most }

// NewOwn is one with nothing kept, on the day of every test.
func NewOwn() *Own { return &Own{Day: Today} }

// Kept is it as the desk is given it.
func (o *Own) Kept() application.Own {
	return application.Own{Things: &o.Things, Sessions: &o.Sessions, Samples: &o.Samples, Today: func() dates.Date { return o.Day }, Trace: &o.Trace, Marker: &o.Marker}
}

// Picture stands for a photograph: a plain grey one, so that a photograph changed or added
// changes no golden image.
func Picture(string, bool) (image.Image, error) {
	const wide, tall, grey = 400, 300, 0xc0
	img := image.NewGray(image.Rect(0, 0, wide, tall))
	for i := range img.Pix {
		img.Pix[i] = grey
	}
	return img, nil
}

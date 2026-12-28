// Package mydesk is where what the reader keeps of their own is kept (FR-090, FR-091, FR-101): a
// file of the pens, inks and papers, one of the sessions, one of the trace of a pen and a notebook
// for each session's sample.
package mydesk

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"

	"remarkablepro-common/application/logging"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/infrastructure/clock"
	"remarkablepro-common/infrastructure/notebooks"
	"remarkablepro-common/infrastructure/statefile"
	"remarkablepro-common/infrastructure/strokes"

	"scribarium/internal/application"
	"scribarium/internal/domain/desk"
)

const (
	thingsFile   = "desk.json"
	sessionsFile = "sessions.json"
	samplesDir   = "sessions"
	// The formats version the files.
	thingsFormat, sessionsFormat = 1, 1
)

// ErrDamaged refuses entries that could not have been entered.
var ErrDamaged = errors.New("not what a desk holds")

// In is what is kept in a folder. The marker that measures a trace is not among it.
func In(folder string, log logging.Logger) application.Own {
	return application.Own{
		Things:   &store[desk.Thing, thing]{kept: statefile.New[file[desk.Thing, thing]](filepath.Join(folder, thingsFile), thingsFormat), as: wired},
		Sessions: &store[desk.Session, session]{kept: statefile.New[file[desk.Session, session]](filepath.Join(folder, sessionsFile), sessionsFormat), as: func(s desk.Session) session { return session(s) }},
		Samples:  notebooks.ByNumber(filepath.Join(folder, samplesDir), log),
		Today:    clock.Today,
		Trace:    traces{statefile.New[traced](filepath.Join(folder, traceFile), traceFormat)},
	}
}

// entry is one as the app has it; written is it as a file has it.
type entry interface {
	Number() int
	Valid() bool
}

type written[E entry] interface{ entry() E }

// file is the entries as they are written. Highest is the highest number there has been, so that
// a number stands for one entry alone.
type file[E entry, W written[E]] struct {
	Highest int
	Entries []W
}

// UnmarshalJSON refuses entries that could not have been entered and two of one number, so that
// the file they are from is set aside and not written over.
func (f *file[E, W]) UnmarshalJSON(raw []byte) error {
	type plain file[E, W]
	if err := json.Unmarshal(raw, (*plain)(f)); err != nil {
		return err
	}
	seen := map[int]bool{}
	for _, w := range f.Entries {
		e := w.entry()
		if n := e.Number(); !e.Valid() || seen[n] || n > f.Highest {
			return fmt.Errorf("%w: entry %d", ErrDamaged, n)
		}
		seen[e.Number()] = true
	}
	return nil
}

// store keeps the entries of one file. Only the run loop uses it.
type store[E entry, W written[E]] struct {
	kept    statefile.File[file[E, W]]
	as      func(E) W
	highest int
}

// Read answers the entries kept, none when there is no file. A file that cannot be read is moved
// aside.
func (s *store[E, W]) Read() (all []E, err error) {
	f, err := s.kept.Read()
	if err != nil {
		return nil, err
	}
	for _, w := range f.Entries {
		all = append(all, w.entry())
	}
	s.highest = f.Highest
	return all, nil
}

// Write keeps all in place of those before.
func (s *store[E, W]) Write(all []E) error {
	f := file[E, W]{Highest: s.highest}
	for _, e := range all {
		f.Highest = max(f.Highest, e.Number())
		f.Entries = append(f.Entries, s.as(e))
	}
	if err := s.kept.Write(f); err != nil {
		return err
	}
	s.highest = f.Highest
	return nil
}

// Highest is the highest number an entry was ever kept with.
func (s *store[E, W]) Highest() int { return s.highest }

// The entries as a file has them.
type (
	words struct {
		Typed   string          `json:",omitempty"`
		Strokes strokes.Strokes `json:",omitempty"`
	}
	thing struct {
		N                int
		Sort             desk.Sort
		Name, Maker, Tip words
		Kind, Called     string `json:",omitempty"` // the ID of the kind and its name
		OwnKind          words
		Since            dates.Date
		Gone             bool `json:",omitempty"`
	}
	session desk.Session
)

func (s session) entry() desk.Session { return desk.Session(s) }

func put(w ink.Words) words     { return words{w.Typed, w.Strokes} }
func (w words) back() ink.Words { return ink.Words{Typed: w.Typed, Strokes: w.Strokes} }

func wired(t desk.Thing) thing {
	return thing{N: t.N, Sort: t.Sort, Name: put(t.Name), Maker: put(t.Maker), Tip: put(t.Tip),
		Kind: t.Kind.ID, Called: t.Kind.Name, OwnKind: put(t.Kind.Own), Since: t.Since, Gone: t.Gone}
}

func (t thing) entry() desk.Thing {
	return desk.Thing{N: t.N, Sort: t.Sort, Name: t.Name.back(), Maker: t.Maker.back(), Tip: t.Tip.back(),
		Kind: desk.Kind{ID: t.Kind, Name: t.Called, Own: t.OwnKind.back()}, Since: t.Since, Gone: t.Gone}
}

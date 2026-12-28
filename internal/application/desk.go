// Package application is what the app shows and how it answers the reader: the page showing,
// where each subject was left and the words and figures of each page, ready to be drawn. The
// bookmarks, the notes and the search are the shared desk's.
package application

import (
	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/logging"
	"remarkablepro-common/domain/countries"

	"scribarium/internal/domain/collection"
	"scribarium/internal/domain/makers"
	"scribarium/internal/domain/matter"
	"scribarium/internal/domain/mechanisms"
	"scribarium/internal/domain/moments"
	"scribarium/internal/domain/science"
)

// Sources are what the pages show.
type Sources struct {
	Collection *collection.List
	Mechanisms *mechanisms.List
	Moments    *moments.Line
	Makers     *makers.List
	Lookup     *makers.Lookup
	Inks       *matter.Inks
	Surfaces   *matter.Surfaces
	Science    *science.List
	Outlines   *countries.Outlines
}

// Desk is what is showing. Only the run loop uses it.
type Desk struct {
	Sources
	*atlas.Desk[Subject, Page]
	page  Page
	own   Own
	mine  *mine
	trace *tracing
}

// Open is the desk on the front page with each subject as it first shows (FR-009) and the
// bookmarks. A state that cannot be read is logged and leaves none of them.
func Open(from Sources, own Own, store atlas.Store[Page], books atlas.Notebooks, log logging.Logger) *Desk {
	d := &Desk{Sources: from, own: own}
	d.openMine(books, log)
	d.openTrace(log)
	d.Desk = atlas.Open(atlas.Seam[Subject, Page]{
		Page: &d.page, Subjects: Subjects, Topic: d.topic, NotFor: notFor,
		On: func(p Page) atlas.Topic[Page] { return d.on(p).topic(p.Subject) },
	}, store, books, log)
	return d
}

// on is a desk of the same data showing p. It has nothing of the shared desk, which shows the
// page of the first.
func (d *Desk) on(p Page) *Desk {
	at := *d
	at.Desk, at.page = nil, p
	return &at
}

// topic is a subject as the shared desk uses it; nil for the front page.
func (d *Desk) topic(s Subject) atlas.Topic[Page] {
	rest := ofSubject{Desk: d, of: s}
	switch s {
	case Collection:
		if d.OnAnObject() {
			return objectTopic{collectionTopic{rest}}
		}
		if d.page.Collection.View == WhereMade {
			return whereTopic{collectionTopic{rest}}
		}
		return collectionTopic{rest}
	case Mechanisms:
		return mechanismsTopic{rest}
	case Timeline:
		return timelineTopic{rest}
	case Makers:
		return makersTopic{rest}
	case Inks:
		return inksTopic{rest}
	case Surfaces:
		return surfacesTopic{rest}
	case Science:
		return scienceTopic{rest}
	case Laboratory:
		return laboratoryTopic{rest}
	case MyDesk:
		return deskTopic{rest}
	}
	return nil
}

// ofSubject is what the topics of all the subjects have in common: the desk, with which of them it is.
type ofSubject struct {
	atlas.Bare
	*Desk
	of Subject
}

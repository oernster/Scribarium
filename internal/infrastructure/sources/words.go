// Package sources is what the app has built in, by the sources it names. Only
// cmd/packscribarium uses it, never the app.
package sources

import (
	"fmt"
	"strings"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/passage"

	"scribarium/internal/infrastructure/packed"
)

// Told is some words with what they are of.
type Told struct {
	Of string
	cited.Words
}

// Words are all the sentences built in, wherever they stand.
func Words(all packed.All) (out []Told) {
	add := func(of string, groups ...[]cited.Words) {
		for _, g := range groups {
			for _, w := range g {
				out = append(out, Told{of, w})
			}
		}
	}
	one := func(of string, w *cited.Words) {
		if w != nil {
			out = append(out, Told{of, *w})
		}
	}
	for _, k := range all.Collection.Kinds.All() {
		add(k.ID, k.Words)
	}
	for _, o := range all.Collection.Objects.All() {
		one(o.ID, o.Words)
	}
	for _, m := range all.Mechanisms.All() {
		add(m.ID, m.Explains, m.History, m.Disputed, m.Forms)
		for i := range m.Parts {
			one(m.ID, &m.Parts[i].Words)
		}
		for i := range m.Steps {
			one(m.ID, &m.Steps[i].Words)
		}
	}
	for _, m := range all.Moments.All() {
		add(m.ID, m.Words)
		if m.Other != nil {
			one(m.ID, &m.Other.Words)
		}
	}
	for _, m := range all.Makers.All() {
		add(m.ID, m.Words, m.Disputed)
	}
	for _, i := range all.Inks.All() {
		add(i.ID, i.Words, i.Light, i.Water, i.Time)
	}
	for _, s := range all.Surfaces.All() {
		add(s.ID, s.Words)
		for _, w := range s.Wrote {
			one(s.ID, w.Words)
		}
	}
	for _, p := range all.Science.All() {
		add(p.ID, p.Words)
	}
	return out
}

// Passages are the sentences built in, by what each is of: those of Wikipedia's articles, then
// those of other pages.
func Passages(all packed.All) (articles map[string]passage.Passage, pages map[string]cited.Words) {
	articles, pages = map[string]passage.Passage{}, map[string]cited.Words{}
	for i, w := range Words(all) {
		key := fmt.Sprintf("%s (%d)", w.Of, i)
		if title, ok := strings.CutPrefix(w.From.Name, cited.FromWiki); ok {
			articles[key] = passage.Passage{Article: title, Revision: w.From.Revision, Sentences: w.Sentences}
		} else {
			pages[key] = w.Words
		}
	}
	return articles, pages
}

// Package sources is what the app has built in, by the sources it names. Only
// cmd/packscribarium uses it, never the app.
package sources

import (
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/passage"
	"remarkablepro-common/infrastructure/sources"

	"scribarium/internal/infrastructure/packed"
)

// Words are all the sentences built in, wherever they stand.
func Words(all packed.All) (out []sources.Told) {
	add := func(of string, groups ...[]cited.Words) {
		for _, g := range groups {
			for _, w := range g {
				out = append(out, sources.Told{Of: of, Words: w})
			}
		}
	}
	one := func(of string, w *cited.Words) {
		if w != nil {
			out = append(out, sources.Told{Of: of, Words: *w})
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
	for _, m := range all.Lookup.All() {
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
	return sources.Passages(Words(all))
}

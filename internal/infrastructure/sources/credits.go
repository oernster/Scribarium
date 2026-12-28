package sources

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/infrastructure/freepicture"
	"remarkablepro-common/infrastructure/sources"

	"scribarium/internal/infrastructure/packed"
)

// Shot is a photograph to be made with the name of what is on it.
type Shot struct {
	sources.Shot
	Name string
}

// Shots are the photographs: the objects', the kinds', the inks', the surfaces', then those of the
// makers and of the moments.
func Shots(all packed.All) (out []Shot) {
	add := func(key, name string, p *cited.Picture) {
		if p != nil {
			out = append(out, Shot{sources.Shot{Key: key, Picture: *p}, name})
		}
	}
	for _, o := range all.Collection.Objects.All() {
		add(o.ID, o.Name, o.Picture)
	}
	for _, k := range all.Collection.Kinds.All() {
		add(packed.OfAKind+k.ID, k.Name+": "+k.Shows, k.Picture)
	}
	for _, i := range all.Inks.All() {
		add(packed.OfAnInk+i.ID, i.Title, i.Picture)
	}
	for _, s := range all.Surfaces.All() {
		add(packed.OfASurface+s.ID, s.Title, s.Picture)
	}
	for _, m := range all.Makers.All() {
		if m.Portrait != nil {
			add(packed.OfAPerson+m.ID, m.Name, &m.Portrait.Picture)
		}
		add(packed.OfAMakersOwn+m.ID, m.Name+": "+m.Shows, m.Picture)
	}
	for _, m := range all.Moments.All() {
		add(packed.OfAMoment+m.ID, m.Label+": "+m.Shows, m.Picture)
	}
	return out
}

const (
	photographsHead = `# Sources of what is built in

` + "`cmd/packscribarium`" + ` writes this file from the lists built into Scribarium, so the two always
agree. [NOTICE.md](NOTICE.md) says what each licence covers.

## Photographs

Each is made smaller and is otherwise unchanged. Each is linked to the page that publishes it and to
its licence. A picture in the public domain has no licence to link: its page says why it is free.
What is not listed has no photograph here.

| What | Picture | Maker | Licence |
|---|---|---|---|
`
	articlesHead = `
## Articles

The words are whole sentences of these articles of the English Wikipedia, under
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/), each from the revision linked.

`
	pagesHead = `
## Other pages, patents and measurements

Whole sentences, figures and the constructions that drawings follow.

| Source | Licence or terms |
|---|---|
`
	recordsHead = `
## Records

What an object is made of, its size, its maker and its date are as the record of its museum has them.
The page of each photograph above leads to that record or tells of it.

- The country each object is counted under on the map is the one its record names, by the place it was
  made or found, else by a culture that is a country's name; it is the country as it is today. One
  with no single country is on no map.
- The outlines of the countries are from [Natural Earth](https://www.naturalearthdata.com/)
  5.1.2 at 1:50 million, in the public domain, with Crimea drawn as part of Ukraine.
`
)

// link is a name in a table with the address it leads to; the name alone without one.
func link(name, address string) string {
	if name = freepicture.Cell(name); address != "" {
		name = "[" + name + "](" + address + ")"
	}
	return name
}

// named are the sources of everything built in but the photographs, each once and by name.
func named(all packed.All) (out []cited.Source) {
	for _, w := range Words(all) {
		out = append(out, w.From)
	}
	for _, m := range all.Mechanisms.All() {
		out = append(out, m.Drawn...)
	}
	for _, p := range all.Science.All() {
		if p.Formula != nil {
			out = append(out, p.Formula.From)
		}
	}
	for _, v := range all.Science.Values.All() {
		out = append(out, v.From)
	}
	slices.SortFunc(out, func(a, b cited.Source) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.Address, b.Address))
	})
	return slices.CompactFunc(out, func(a, b cited.Source) bool { return a.Name == b.Name && a.Address == b.Address })
}

// Credits are the sources of everything built in with whoever made the photographs, as
// SOURCES.md says it (FR-004).
func Credits(all packed.All) string {
	var shots, articles, pages strings.Builder
	for _, s := range Shots(all) {
		fmt.Fprintf(&shots, "| %s | %s | %s | %s |\n", freepicture.Cell(s.Name), link(s.File, s.Address), freepicture.Cell(s.Maker), link(s.Licence, s.LicenceAddress))
	}
	for _, s := range named(all) {
		if title, ok := strings.CutPrefix(s.Name, cited.FromWiki); ok {
			fmt.Fprintf(&articles, "- %s\n", link(title, s.Address))
			continue
		}
		at, _ := freepicture.Licence(s.Licence)
		fmt.Fprintf(&pages, "| %s | %s |\n", link(s.Name, s.Address), link(s.Licence, at))
	}
	return photographsHead + shots.String() + articlesHead + articles.String() + pagesHead + pages.String() + recordsHead
}

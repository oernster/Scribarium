package main

import (
	"context"
	"os"
	"strings"
	"testing"

	"remarkablepro-common/infrastructure/pinned"
	shared "remarkablepro-common/infrastructure/sources"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/testkit/sourcekit"

	"scribarium/internal/infrastructure/packed"
	"scribarium/internal/infrastructure/sources"
)

const (
	aPage    = "https://example.com/pens"
	aPicture = "https://example.com/pen.jpg"
)

// bench is a packer of two objects, written as the files of the data are. Each plant is a pair of
// words, the first replaced by the second.
func bench(t *testing.T, plant ...string) packer {
	t.Helper()
	shot := sourcekit.Photograph(t)
	has := sourcekit.Site{Article: shared.Page{Title: "Pen", Plain: "Apenmakesmarks."}, At: map[string]string{aPage: "<p>It was cut from a reed.</p>", aPicture: shot}}
	list := strings.NewReplacer(append(plant, "SHOT", pinned.Sum([]byte(shot)))...).Replace(`[{"ID": "pen", "Name": "A pen",
"Words": {"Sentences": ["A pen makes marks."], "From": {"Name": "Wikipedia: Pen", "Address": "https://en.wikipedia.org/w/index.php?oldid=7", "Licence": "CC BY-SA 4.0", "Revision": 7}},
"Picture": {"File": "Pen.jpg", "Maker": "Somebody", "Licence": "Public domain", "Copy": "` + aPicture + `", "Sum": "SHOT"}},
{"ID": "reed", "Name": "A reed", "Words": {"Sentences": ["It was cut from a reed."], "From": {"Name": "A page", "Address": "` + aPage + `", "Licence": "CC0"}}}]`)
	files := map[string]string{}
	for _, name := range packed.Lists {
		body := "[]"
		if name == packed.ObjectsFile {
			body = list
		}
		files[name] = body
	}
	all, err := packed.Read(os.DirFS(sourcekit.Files(t, files)))
	if err != nil {
		t.Fatal(err)
	}
	return packer{Holding: sourcekit.Holding(t, has), all: all}
}

// FR-004, FR-011: a good list passes each part, makes its photographs alone and writes its
// credits.
func TestAGoodListPasses(t *testing.T) {
	t.Parallel()
	p := bench(t)
	sourcekit.Good{In: packed.Photographs, Key: "pen", Credit: "| A pen | "}.Passes(t, p.Holding, p.parts())
}

// Whatever its source does not have stops the part that checks it, with the name of what it is
// of; a page that answers no program is told to be for an eye.
func TestEachPartFindsItsFault(t *testing.T) {
	t.Parallel()
	sourcekit.Found(t, func(plant ...string) []shared.Part { return bench(t, plant...).parts() }, map[string]sourcekit.Fault{
		"a sentence":          {Part: "articles", Of: "pen", Plant: []string{"A pen makes marks.", "A pen makes music."}},
		"a revision":          {Part: "articles", Of: "pen", Plant: []string{`"Revision": 7`, `"Revision": 8`}},
		"a page's sentence":   {Part: "pages", Of: "reed", Plant: []string{"It was cut from a reed.", "It was cut from a quill."}},
		"a page":              {Part: "pages", Of: "nothing is at", Plant: []string{aPage, aPage + "2"}},
		"a picture's sum":     {Part: "photographs", Of: "pen", Plant: []string{"SHOT", pinned.Sum([]byte("another"))}},
		"a picture's licence": {Part: "photographs", Of: "pen", Plant: []string{"Public domain", "CC BY-NC 4.0"}},
	})
	if says, err := bench(t, aPage, "http://n2t.net/ark:/65665/1").pages(context.Background()); err != nil || !strings.Contains(says, "0 sentences stand in their pages; 1 are for an eye") {
		t.Errorf("a page that answers no program is answered with %q, %v", says, err)
	}
}

// FR-004, FR-011: the fonts have every letter of the words built in, so none is drawn as a box.
func TestTheFontsHaveEveryLetter(t *testing.T) {
	t.Parallel()
	held := atlaskit.Letters(t, "a brush (筆)")
	all, err := packed.Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range sources.Words(all) {
		held(w.Of, append(w.Sentences, w.From.Name)...)
	}
	for _, o := range all.Collection.Objects.All() {
		held(o.ID, o.Name, o.Maker, o.Date, o.Place, o.Materials, o.Size, o.Museum, o.Number)
	}
	for _, k := range all.Collection.Kinds.All() {
		held(k.ID, append(k.Also, k.Name, k.Marks, k.Ink, k.On)...)
	}
	for _, m := range all.Mechanisms.All() {
		held(m.ID, m.Name)
	}
	for _, m := range all.Moments.All() {
		held(m.ID, m.Label, m.Date, m.Place, m.Shows)
	}
	for _, m := range all.Makers.All() {
		held(m.ID, m.Name, m.Role, m.Life, m.Shows)
	}
	for _, i := range all.Inks.All() {
		held(i.ID, i.Title, i.Shows, i.Caption, i.Under)
	}
	for _, s := range all.Surfaces.All() {
		held(s.ID, s.Title, s.Shows, s.Caption, s.Under)
	}
	for _, p := range all.Science.All() {
		if held(p.ID, p.Title); p.Formula != nil {
			held(p.ID, p.Formula.Text)
			for _, l := range p.Formula.Letters {
				held(p.ID, l.Letter, l.Means)
			}
		}
	}
	for _, v := range all.Science.Values.All() {
		held(v.ID, v.Of, v.Quantity, v.Value, v.Unit, v.Spread, v.Method, v.Given, v.From.Name)
	}
	for _, s := range sources.Shots(all) {
		held(s.Key, s.Maker, s.Licence)
	}
}

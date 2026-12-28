package packed

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"scribarium/internal/domain/makers"
)

// FR-104, FR-105, FR-108, FR-112, FR-115: the makers of each craft are as many as REQUIREMENTS.md
// says, in as many countries; they are filed by the name they are looked up under; whoever has no
// sentence has a source; no label says that a firm closed.
func TestTheMakersToLookUp(t *testing.T) {
	t.Parallel()
	all := load(t).Lookup
	for craft, want := range map[makers.Craft]int{makers.Paper: 208, makers.Ink: 31, makers.Pens: 93, makers.Pencils: 45, makers.Typewriters: 44, makers.Other: 55} {
		if got := len(all.In(craft, "")); got != want {
			t.Errorf("%d makers of %s, not %d", got, craft, want)
		}
	}
	if n := len(all.Lands(makers.Paper)); n != 39 {
		t.Errorf("paper has makers in %d countries, not 39", n)
	}
	told := 0
	for _, m := range all.All() {
		if len(m.Words) > 0 {
			told++
		}
		if len(m.Words) == 0 && m.Record == nil {
			t.Errorf("%s has neither a sentence nor a source", m.ID)
		}
		if strings.Contains(m.Life+m.Role, "closed") {
			t.Errorf("%s is said to have closed: %s, %s", m.ID, m.Life, m.Role)
		}
	}
	if untold := len(all.All()) - told; untold != 89 {
		t.Errorf("%d makers have facts only, not 89", untold)
	}
	for id, letter := range map[string]string{"james-whatman": "W", "jarvenoja-mollby-pappersbruk": "J"} {
		at := slices.IndexFunc(all.All(), func(m makers.Maker) bool { return m.ID == id })
		if at < 0 || makers.Initial(&all.All()[at]) != letter {
			t.Errorf("%s does not stand under %s", id, letter)
		}
	}
	pelikan := func(in []*makers.Maker) bool {
		return slices.ContainsFunc(in, func(m *makers.Maker) bool { return m.ID == "pelikan" })
	}
	if !pelikan(all.In(makers.Ink, "")) || !pelikan(all.In(makers.Pens, "")) {
		t.Error("Pelikan is not under both of its crafts")
	}
}

// FR-104: a maker who cannot be looked up is refused.
func TestAMakerThatCannotBeFoundIsRefused(t *testing.T) {
	t.Parallel()
	const good = `"ID": "a", "Is": "firm", "Filed": "A", "Crafts": ["paper"], "Countries": ["France"], "Record": {"Name": "n", "Address": "https://www.wikidata.org/", "Licence": "CC0 1.0"}`
	if _, err := Read(folder(MoreFile, `[{`+good+`}]`)); err != nil {
		t.Errorf("a good one: %v", err)
	}
	for what, in := range map[string]fstest.MapFS{
		"twice":             folder(MoreFile, `[{`+good+`}, {`+good+`}]`),
		"no name to file":   folder(MoreFile, `[{`+strings.Replace(good, `"Filed": "A"`, `"Filed": ""`, 1)+`}]`),
		"no such craft":     folder(MoreFile, `[{`+strings.Replace(good, `"paper"`, `"swords"`, 1)+`}]`),
		"no craft":          folder(MoreFile, `[{`+strings.Replace(good, `"paper"`, ``, 1)+`}]`),
		"no country":        folder(MoreFile, `[{`+strings.Replace(good, `"France"`, ``, 1)+`}]`),
		"no source":         folder(MoreFile, `[{`+good[:strings.Index(good, `, "Record"`)]+`}]`),
		"neither of a sort": folder(MoreFile, `[{`+strings.Replace(good, `"firm"`, `"legend"`, 1)+`}]`),
	} {
		if _, err := Read(in); !errors.Is(err, ErrData) {
			t.Errorf("%s: answered %v", what, err)
		}
	}
}

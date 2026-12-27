package packed

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"scribarium/internal/domain/collection"
	"scribarium/internal/domain/makers"
	"scribarium/internal/domain/mechanisms"
	"scribarium/internal/domain/science"
)

// notices are the words that every page of an object has for what its record says it is: none
// for what is the thing itself.
var notices = map[string]string{
	"original as far as the record says": "", "ancient model of the instrument": "Model", "patent model": "Model",
}

// unnamed is where a record is that need not name the holder of its object: the page then says
// that it is not known (FR-005).
const unnamed = "https://commons.wikimedia.org/"

// faultyObject is what is wrong with how an object is told (FR-020, FR-026, FR-027).
func faultyObject(o collection.Object) (wrong []string) {
	say := func(form string, of ...any) { wrong = append(wrong, fmt.Sprintf(form, of...)) }
	if o.Name == "" || o.Region == "" || o.Museum == "" && !strings.HasPrefix(o.Page, unnamed) || o.Record == "" || !strings.HasPrefix(o.Page, "http") {
		say("its record is %q, %q, %q, %q at %q", o.Name, o.Museum, o.Region, o.Record, o.Page)
	}
	if o.Dated && o.Date == "" {
		say("it is dated %d and has no date", o.Year)
	}
	if word, known := notices[o.Is]; !known || o.Notice != word {
		say("it is %q and says %q", o.Is, o.Notice)
	}
	if o.Strong && o.Picture == nil {
		say("a strong photograph of nothing")
	}
	if len(o.Makers) > 0 && (o.Maker == "" || o.Notice != "") {
		say("%v made it and its record names %q", o.Makers, o.Maker)
	}
	for _, s := range []string{o.Name, o.Maker, o.Date, o.Place, o.Materials, o.Size, o.Museum, o.Number} {
		if s != strings.TrimSpace(s) || strings.ContainsAny(s, "<>\n") || strings.Contains(s, "  ") {
			say("a box says %q", s)
		}
	}
	return wrong
}

// FR-005, FR-026, FR-027, FR-051: every object is told as its record has it.
func TestTheObjectsAreClean(t *testing.T) {
	t.Parallel()
	said, last := map[string]bool{}, -100000
	for _, o := range load(t).Collection.Objects.All() {
		for _, w := range faultyObject(o) {
			t.Errorf("%s: %s", o.ID, w)
		}
		if o.Dated && o.Year < last {
			t.Errorf("%s is of %d, after %d", o.ID, o.Year, last)
		}
		if said[o.Is] = true; o.Dated {
			last = o.Year
		}
	}
	for is := range notices {
		if !said[is] {
			t.Errorf("none is %q", is)
		}
	}
}

// Each fault is found where it is planted.
func TestAFaultInAnObjectIsFound(t *testing.T) {
	t.Parallel()
	good := *load(t).Collection.Objects.One("cleveland-museum-of-art-1942-232")
	if wrong := faultyObject(good); len(wrong) != 0 || !good.Dated || !good.Strong {
		t.Fatalf("it has a fault to begin with: %q", wrong)
	}
	for name, plant := range map[string]func(*collection.Object){
		"no museum":     func(o *collection.Object) { o.Museum = "" },
		"no terms":      func(o *collection.Object) { o.Record = "" },
		"no page":       func(o *collection.Object) { o.Page = "" },
		"no date":       func(o *collection.Object) { o.Date = "" },
		"a model":       func(o *collection.Object) { o.Is = "patent model" },
		"a word alone":  func(o *collection.Object) { o.Notice = "Model" },
		"no photograph": func(o *collection.Object) { o.Picture = nil },
		"a mark":        func(o *collection.Object) { o.Materials = "<i>ink</i>" },
		"a loose end":   func(o *collection.Object) { o.Size = "3 cm " },
		"a made maker":  func(o *collection.Object) { o.Makers, o.Maker = []string{"parker"}, "" },
	} {
		bad := good
		plant(&bad)
		if len(faultyObject(bad)) == 0 {
			t.Errorf("%s goes unseen", name)
		}
	}
}

// wordless are the kinds that no source held has a free sentence about: their pages say so
// (FR-005).
var wordless = []string{"brush-rest", "palette"}

// FR-011, FR-021, FR-030, FR-042, FR-050, FR-055, FR-060, FR-063: whatever has a page has
// something told on it with its source; each group has something in it.
func TestWhateverHasAPageIsToldOf(t *testing.T) {
	t.Parallel()
	all := load(t)
	told := map[string]int{}
	for _, k := range all.Collection.Kinds.All() {
		if (len(k.Words) == 0) != slices.Contains(wordless, k.ID) {
			t.Errorf("%s: %d passages", k.ID, len(k.Words))
		}
		if k.Marks == "" || k.Ink == "" || k.On == "" {
			t.Errorf("%s marks by %q, with %q, on %q", k.ID, k.Marks, k.Ink, k.On)
		}
	}
	for _, m := range all.Mechanisms.All() {
		told[m.ID] = len(m.Explains)
	}
	for _, m := range all.Moments.All() {
		told[m.ID] = len(m.Words)
	}
	for _, m := range all.Makers.All() {
		told[m.ID] = len(m.Words)
	}
	for _, i := range all.Inks.All() {
		told[i.ID] = len(i.Words)
	}
	for _, s := range all.Surfaces.All() {
		told[s.ID] = len(s.Words)
	}
	for _, p := range all.Science.All() {
		told[p.ID] = len(p.Words)
	}
	for who, n := range told {
		if n == 0 {
			t.Errorf("%s: nothing is told of it", who)
		}
	}
	for g := range mechanisms.Groups {
		if len(all.Mechanisms.Of(g)) == 0 {
			t.Errorf("no mechanism is one of %q", g)
		}
	}
	for g := range science.Groups {
		if len(all.Science.Of(g)) == 0 {
			t.Errorf("no principle is one of %q", g)
		}
	}
}

// FR-022, FR-057, FR-058: a kind and a family without an object are there to be told of; two
// sources differ about Prussian blue and both are shown.
func TestWhatIsNotHeldAndWhereSourcesDiffer(t *testing.T) {
	t.Parallel()
	all := load(t)
	none := 0
	for _, k := range all.Collection.Kinds.All() {
		if (k.Object == "") != (len(all.Collection.OfKind(k.ID)) == 0) {
			t.Errorf("%s shows %q of %d", k.ID, k.Object, len(all.Collection.OfKind(k.ID)))
		}
		if k.Object == "" {
			none++
		}
	}
	if none == 0 {
		t.Error("every kind has an object: FR-022 is about none")
	}
	for _, i := range all.Inks.All() {
		from := map[string]bool{}
		for _, w := range slices.Concat(i.Light, i.Water, i.Time) {
			from[w.From.Name] = true
		}
		if i.Differ != (i.ID == "prussian-blue") || i.Differ && len(from) < 2 {
			t.Errorf("%s: that they differ is %v, from %d sources", i.ID, i.Differ, len(from))
		}
	}
}

// day is how the app writes a day.
const day = "2 January 2006"

// FR-044, FR-050, FR-052: a patent's days are days, the first before the second; the makers
// stand in the order they lived; a portrait that is no likeness says so.
func TestTheMakers(t *testing.T) {
	t.Parallel()
	all := load(t).Makers
	unlike := map[string]bool{}
	for _, m := range all.All() {
		for _, p := range m.Patents {
			var at [2]time.Time
			for i, s := range []string{p.Filed, p.Granted} {
				if s == "" {
					continue
				}
				d, err := time.Parse(day, s)
				if err != nil {
					t.Errorf("%s: %s is of %q", m.ID, p.Number, s)
				}
				at[i] = d
			}
			if p.Number == "" || p.Filed == "" && p.Granted == "" || p.Granted != "" && at[1].Before(at[0]) {
				t.Errorf("%s: %q was filed on %q and granted on %q", m.ID, p.Number, p.Filed, p.Granted)
			}
		}
		if m.Portrait != nil {
			if of := m.Portrait.Of; of != "" && !slices.Contains(makers.Unlike, of) {
				t.Errorf("%s: the portrait is %q", m.ID, of)
			}
			unlike[m.Portrait.Of] = true
		}
	}
	if len(unlike) != len(makers.Unlike)+1 {
		t.Errorf("the portraits are %v", unlike)
	}
	for what, of := range map[string][]*makers.Maker{"people": all.People(), "firms": all.Firms()} {
		if !slices.IsSortedFunc(of, func(a, b *makers.Maker) int { return cmp.Compare(a.Begun, b.Begun) }) {
			t.Errorf("the %s are not in the order of their years", what)
		}
	}
	if m := all.One("fisher"); m == nil || len(m.Disputed) == 0 {
		t.Error("the disputed sentence is on no page")
	}
}

// FR-056, NFR-ACCURATE-001: no figure stands without how it was measured, what at and by whom.
func TestAFigureIsNeverAlone(t *testing.T) {
	t.Parallel()
	cold := 0
	for _, v := range load(t).Science.Values.All() {
		if v.Of == "" || v.Quantity == "" || v.Value == "" || v.Unit == "" || v.Method == "" || v.Given == "" || v.From.Name == "" || v.From.Licence == "" {
			t.Errorf("%s: %+v", v.ID, v)
		}
		if !v.Warm {
			cold++
		}
	}
	if cold == 0 {
		t.Error("every figure has its temperature: FR-056 is about those without")
	}
}

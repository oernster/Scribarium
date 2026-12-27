package application_test

import (
	"slices"
	"strings"
	"testing"

	. "scribarium/internal/application"
	"scribarium/internal/domain/collection"
	"scribarium/internal/domain/makers"
)

// FR-050, FR-052: the legend and 29 people in the order they lived, then ten firms; who has no
// portrait and whose is no likeness is said.
func TestTheMakers(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Makers)
	of := d.TheMakers()
	same(t, "all of them", len(of.Of), 40)
	same(t, "the first firm", of.FirstFirm, 30)
	same(t, "nobody was looked at", of.Last, 0)
	same(t, "the legend first", of.Of[0].Role, "general, named by a legend")
	same(t, "a likeness imagined", of.Of[1].Unlike, "picture imagined later")
	same(t, "none held", of.Of[0].Held, false)
	seen := map[string]bool{}
	for i, m := range of.Of {
		same(t, m.Name+" is there once", seen[m.ID], false)
		seen[m.ID] = true
		same(t, m.Name+" is a firm", d.Desk.Makers.One(m.ID).Is == makers.Firm, i >= of.FirstFirm)
		same(t, "a firm has no portrait", m.Held && i >= of.FirstFirm, false)
		same(t, m.Name+" has words", m.Life != "" && m.Role != "", true)
	}
	d.SeeMaker("biro")
	d.First()
	same(t, "back on the list", d.Page().Makers.View, AllMakers)
	last := d.TheMakers()
	same(t, "at the one that was showing", last.Of[last.Last].ID, "biro")
}

// FR-003, FR-051: the page of the drawing.
func TestAMakersPage(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeMaker("gray")
	of := d.TheMaker()
	same(t, "the title", d.Head().Title, "Elisha Gray")
	same(t, "the credit", d.Head().Credit, "Words: Wikipedia, CC BY-SA 4.0. Portrait: John Andrew Moore Passmore, public domain.")
	same(t, "life", of.Life, "2 August 1835 to 21 January 1901")
	same(t, "role", of.Role, "electrical engineer")
	same(t, "what is shown", of.Shows, "The first model that was sold")
	same(t, "whose photograph", of.ShownBy, "Photograph: National Museum of American History; Smithsonian Institution, CC0.")
	same(t, "the moments", len(of.Moments), 2)
	same(t, "one of them", of.Moments[0].Date+" "+of.Moments[0].Label+", "+of.Moments[0].Sort, "1888 Gray patents the telautograph, patent granted")
	same(t, "the patents", len(of.Patents), 3)
	same(t, "one of them", of.Patents[0], MakerPatent{"US 386,815", "13 June 1888", "31 July 1888"})
	same(t, "where it leads", strings.Join(of.Also, "; "), "Telautograph")
	same(t, "an article", of.Read && d.Article() != "", true)
	same(t, "a notebook", noted(t, d), "Elisha Gray, Person")
	d.SeeFromMaker(0)
	same(t, "the way", d.Page().Collection.View, OneKind)
}

// FR-051, FR-053: every page has whole sentences of its sources, each once: those that dispute a
// claim stand among those there must be room for. Every way, object and moment is one built in.
func TestEveryMakersPage(t *testing.T) {
	t.Parallel()
	d := opened()
	disputed, objects := 0, 0
	for _, m := range d.Desk.Makers.All() {
		d.SeeMaker(m.ID)
		of := d.TheMaker()
		for i, s := range of.Words {
			same(t, m.ID+" says it once", slices.Index(of.Words, s), i)
		}
		same(t, m.ID+" says something", of.Must > 0 && of.Must <= len(of.Words), true)
		for _, w := range m.Disputed {
			disputed++
			for _, s := range w.Sentences {
				same(t, m.ID+" says what is disputed", slices.Contains(of.Words[:of.Must], s), true)
			}
		}
		for _, o := range of.Objects {
			objects++
			same(t, m.ID+" made "+o.ID, slices.Contains(d.Collection.Objects.One(o.ID).Makers, m.ID), true)
		}
		for _, at := range of.Moments {
			same(t, at.ID+" is of "+m.ID, slices.Contains(d.Moments.One(at.ID).Makers, m.ID), true)
		}
		for _, p := range of.Patents {
			same(t, p.Number+" has its days", p.Filed != "" && p.Granted != "", true)
		}
		for i := range of.Also {
			d.SeeMaker(m.ID)
			d.SeeFromMaker(i)
			same(t, m.ID+" leads on", d.Page().Subject != Makers, true)
		}
	}
	same(t, "some claims are disputed", disputed > 0, true)
	same(t, "some objects are held", objects, 3)
}

// FR-051: a maker of more objects than have room as photographs leads to the rest by name; the
// credit says where each is credited.
func TestAMakerOfManyObjects(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeMaker("sheaffer")
	same(t, "the credit", d.Head().Credit, "Words: Wikipedia, CC BY-SA 4.0. Objects: on their pages.")
	ways := len(d.TheMaker().Also)
	const more = 2
	some := slices.Clone(d.Collection.Objects.All())
	for i := range MostPictured + more {
		some[i].Makers = []string{"sheaffer"}
	}
	d.Collection = collection.New(d.Collection.Families.All(), d.Collection.Kinds.All(), some)
	of := d.TheMaker()
	same(t, "shown", len(of.Objects), MostPictured)
	left := len(d.Collection.By("sheaffer")) - MostPictured
	same(t, "led to", len(of.Also), ways+left)
	d.SeeFromMaker(ways)
	same(t, "the first of them", d.Page().Collection.Object, d.Collection.By("sheaffer")[MostPictured].ID)
}

// FR-054: a firm's page is told by others than the firm and names no price.
func TestAFirmIsToldOfByOthers(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, m := range d.Desk.Makers.Firms() {
		for _, w := range append(slices.Clone(m.Words), m.Disputed...) {
			same(t, m.ID+" is told of by "+w.From.Name, strings.HasPrefix(w.From.Name, "Wikipedia") || strings.HasPrefix(w.From.Name, "Encyclop"), true)
			for _, s := range w.Sentences {
				same(t, m.ID+" has no price: "+s, strings.ContainsAny(s, "$£€¥"), false)
			}
		}
		d.SeeMaker(m.ID)
		same(t, m.ID+" is a firm", d.TheMaker().Firm, true)
		same(t, "a notebook", noted(t, d), m.Name+", Firm")
	}
}

// FR-012, FR-014: a firm is found by whoever founded it; the arrows go round all of them.
func TestRoundTheMakers(t *testing.T) {
	t.Parallel()
	d := opened()
	all := d.Desk.Makers.All()
	d.SeeMaker(all[len(all)-1].ID)
	d.Move(1)
	same(t, "after the last", d.Page().Makers.Maker, all[0].ID)
	const by = "founded by "
	founded := 0
	for _, m := range all {
		_, founders, ok := strings.Cut(m.Role, by)
		if !ok {
			continue
		}
		founded++
		words, found := strings.Fields(founders)[0], false
		for _, r := range d.Find(words).Rows {
			d.Look(r.At)
			found = found || d.Page().Subject == Makers && d.Page().Makers.Maker == m.ID
		}
		same(t, m.Name+" by "+words, found, true)
	}
	same(t, "some name their founders", founded > 0, true)
}

// FR-006: a page of nobody that is here opens the list.
func TestAKeptMaker(t *testing.T) {
	t.Parallel()
	for what, at := range map[string]MakersAt{"nobody": {View: OneMaker, Maker: "gone"}, "no such view": {View: 9}, "none before the first": {View: -1}} {
		d := opened(Page{Subject: Makers, Makers: at})
		d.Return(0)
		same(t, what, d.Page().Makers.View, AllMakers)
	}
}

// FR-004: what stands behind the figures says how many portraits there are.
func TestBehindTheMakers(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Makers)
	said := ""
	for _, p := range d.Figures().Body {
		said += p.Text + "\n"
	}
	held := 0
	for _, m := range d.TheMakers().Of {
		if m.Held {
			held++
		}
	}
	same(t, "counted", held > 0 && strings.Contains(said, "of the 30 people and none of a firm"), true)
}

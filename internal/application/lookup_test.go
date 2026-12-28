package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"

	. "scribarium/internal/application"
	"scribarium/internal/domain/makers"
)

// theMill is a maker held by facts alone; theFirm is one with words, a founder who is held and an
// article.
const theMill, theFirm = "frenckell-paper-mill", "whatman"

// countOf is how many makers a choice lists.
func countOf(of []atlas.Option, name string) int {
	at := slices.IndexFunc(of, func(o atlas.Option) bool { return o.Name == name })
	if at < 0 {
		return 0
	}
	return of[at].Count
}

// FR-103, FR-104: the lookup opens at paper with all its makers from A to Z; the pages of the inks
// and of the surfaces open it at theirs.
func TestTheLookupOpens(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Makers)
	d.LookUp()
	of := d.TheLookup()
	same(t, "the title", d.Head().Title, "Look up a maker")
	same(t, "a way back", d.Head().Inner, true)
	same(t, "every craft", len(of.Crafts), len(makers.Crafts))
	same(t, "paper first", of.Crafts[0].Name == "Paper" && of.Crafts[0].On, true)
	same(t, "all of its makers", len(of.Of), of.Crafts[0].Count)
	same(t, "from A to Z", slices.IsSortedFunc(of.Of, func(a, b LookedCard) int { return strings.Compare(a.Letter, b.Letter) }), true)
	d.LookUpInk()
	same(t, "ink", strings.HasPrefix(d.TheLookup().Bar, d.TheInks().Makers+": "), true)
	d.LookUpPaper()
	same(t, "paper", strings.HasPrefix(d.TheLookup().Bar, d.TheSurfaces().Makers+": "), true)
	d.First()
	same(t, "back", d.Page().Makers.View, AllMakers)
	d.Move(1)
	same(t, "no arrows on a list", d.Page().Makers.View, AllMakers)
}

// FR-108, FR-109: a country narrows the list and stays while another craft is chosen; a craft with
// nobody there is no choice.
func TestACountryNarrowsTheLookup(t *testing.T) {
	t.Parallel()
	d := opened()
	d.LookUpPaper()
	all := len(d.TheLookup().Of)
	d.ChooseCountry()
	same(t, "the title", d.Head().Title, "Choose a country")
	of := d.TheCountries()
	same(t, "all of them first", of.Of[0], atlas.Option{Name: AllCountries, Count: all, On: true})
	at := slices.IndexFunc(of.Of, func(o atlas.Option) bool { return o.Name == "United Kingdom" })
	d.PickCountry(of.Of[at].At)
	uk := d.TheLookup()
	same(t, "those of the country", len(uk.Of), of.Of[at].Count)
	same(t, "the heading", strings.HasPrefix(uk.Bar, "Paper makers in the United Kingdom: "), true)
	same(t, "bookmarked as", bookmarkedAs(d), "Paper makers in the United Kingdom")
	d.ChooseCountry()
	same(t, "bookmarked as a choice", bookmarkedAs(d), "Paper makers by country")
	d.BackToLookup()
	same(t, "as it was", d.TheLookup().Country, "United Kingdom")
	pens := slices.IndexFunc(uk.Crafts, func(o atlas.Option) bool { return o.Name == "Pens" })
	d.PickCraft(uk.Crafts[pens].At)
	same(t, "pens there", len(d.TheLookup().Of), uk.Crafts[pens].Count)
	d.ChooseCountry()
	d.PickCountry(0)
	same(t, "every country", d.TheLookup().Country, "")
	d.LookUpPaper()
	d.InCountry("Armenia")
	same(t, "no typewriters there", countOf(d.TheLookup().Crafts, "Typewriters"), 0)
	d.AnyCountry()
	same(t, "all again", len(d.TheLookup().Of), all)
}

// bookmarkedAs is what the page showing is called once it is kept.
func bookmarkedAs(d desk) string {
	d.Keep()
	rows, _ := d.Bookmarks()
	return rows[0].Name
}

// FR-104, FR-108: a card has the years alone, then the countries but the one the list is of.
func TestWhatACardSays(t *testing.T) {
	t.Parallel()
	d := opened()
	says := func(name string) LookedCard {
		of := d.TheLookup().Of
		return of[slices.IndexFunc(of, func(c LookedCard) bool { return c.Name == name })]
	}
	d.LookUpPaper()
	same(t, "two countries", says("Spilman, John"), LookedCard{"Spilman, John", "died 1626; United Kingdom, Germany", "died 1626; 2 countries", "S"})
	same(t, "no day", says("Hunter, Dard").Under, "1883 to 1966; United States")
	same(t, "no dates", says("Nash Mill").Under, "dates not known; United Kingdom")
	same(t, "without The", says("The Navigator Company").Letter, "N")
	d.InCountry("Germany")
	same(t, "also", says("Spilman, John").Under, "died 1626; also United Kingdom")
	same(t, "one country", says("Hahnemühle").Under, "founded 1584")
}

// FR-110, FR-111, FR-112: the pages of the drawings.
func TestTheLookedUp(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeMaker(theFirm)
	same(t, "of the lookup alone", d.OnlyLooked(), true)
	of := d.TheLooked()
	same(t, "the title", d.Head().Title, "Whatman")
	same(t, "the credit", d.Head().Credit, "Words: Wikipedia, CC BY-SA 4.0. Dates and facts: Wikipedia; Wikidata, CC0 1.0.")
	same(t, "life", of.Life, "founded 1740")
	same(t, "the first fact", of.Facts[0], atlas.Plain("Country", "United Kingdom"))
	same(t, "the seat", of.Facts[1], atlas.Plain("Seat", "Little Chalfont"))
	same(t, "nothing it sells", len(of.Words), 2)
	same(t, "founded near then", of.NearBar == "Paper makers founded near then" && len(of.Near) == 6, true)
	same(t, "where it leads", strings.Join(of.Also, "; "), "James Whatman; Paper makers: 208; In the United Kingdom: 30")
	same(t, "an article", of.Read && d.Article() != "", true)
	same(t, "a notebook", noted(t, d), "Whatman, Firm")
	d.SeeNear(of.Near[0].At)
	same(t, "a firm founded before", d.Head().Title, of.Near[0].Name)
	d.SeeMaker(theFirm)
	d.SeeFromLooked(0)
	same(t, "its founder", d.Head().Title, "James Whatman")
	same(t, "nobody was founded near a person", len(d.TheLooked().Near), 0)
	d.SeeMaker(theFirm)
	d.SeeFromLooked(2)
	same(t, "the makers of its country", d.TheLookup().Country, "United Kingdom")

	d.SeeMaker(theMill)
	mill := d.TheLooked()
	same(t, "no sentence", strings.Join(mill.Words, ""), NoSentence)
	same(t, "the credit of facts", d.Head().Credit, "Facts: Wikidata, CC0 1.0.")
	same(t, "nothing to read", mill.Read || d.Article() != "", false)
}

// FR-111: where there is no room for all of them those founded furthest off go first.
func TestTheNearest(t *testing.T) {
	t.Parallel()
	of := LookedPage{Near: []NearMaker{{Name: "a"}, {Name: "b"}, {Name: "c"}, {Name: "d"}}, Before: 3}
	for n, want := range map[int]string{9: "abcd", 3: "bcd", 2: "cd", 1: "c", 0: "", -1: ""} {
		got := ""
		for _, m := range of.Nearest(n).Near {
			got += m.Name
		}
		same(t, "as many as have room", got, want)
	}
}

// FR-113: from the lookup the arrows go round its list and the way back leads to it, at the maker
// who showed; from anywhere else a maker of the first list stays in that one.
func TestTheWayBackToTheLookup(t *testing.T) {
	t.Parallel()
	d := opened()
	d.LookUpPaper()
	d.InCountry("China")
	list := d.TheLookup().Of
	d.SeeLooked(0)
	same(t, "of both lists", d.OnlyLooked(), false)
	d.Move(-1)
	same(t, "round the list", d.Page().Makers.View == OneMaker && d.Page().Makers.Maker != "", true)
	for range list {
		d.Move(1)
	}
	d.First()
	same(t, "back on it", d.Page().Makers.View == LookUp && d.Page().Makers.Country == "China", true)
	same(t, "where it was", d.TheLookup().Last, len(list)-1)

	d.SeeMaker("sheaffer")
	d.First()
	same(t, "the first list", d.Page().Makers.View, AllMakers)
	d.SeeMaker("royal-typewriter-company")
	d.First()
	same(t, "the list of its craft", strings.HasPrefix(d.TheLookup().Bar, "Typewriter makers: "), true)
	d.ChooseCountry()
	d.First()
	same(t, "from the countries", d.Page().Makers.View, LookUp)

	d.LookUpPaper()
	d.InCountry("Finland")
	near := d.TheLookup().Of
	d.SeeLooked(slices.IndexFunc(near, func(c LookedCard) bool { return c.Name == "Frenckell paper mill" }))
	d.SeeNear(0)
	same(t, "one of another country leaves it", d.Page().Makers.Country, "")
}

// FR-107, FR-114: every maker is found by name; those of one founder by that.
func TestEveryMakerIsFound(t *testing.T) {
	t.Parallel()
	d := opened()
	found := func(typed, id string) bool {
		for _, r := range d.Find(typed).Rows {
			d.Look(r.At)
			if d.Page().Subject == Makers && d.Page().Makers.Maker == id {
				return true
			}
		}
		return false
	}
	same(t, "by name", found("frenckell", theMill), true)
	same(t, "by founder", found("haggman", theMill), true)
	in := map[string]bool{}
	for _, f := range d.Things() {
		if f.Page.Subject == Makers {
			in[f.Page.Makers.Maker] = true
		}
	}
	same(t, "all of them", len(in), len(d.Lookup.All()))
}

// FR-109: what is kept of a craft, a country or a maker there is none of opens what there is.
func TestAKeptLookup(t *testing.T) {
	t.Parallel()
	for what, c := range map[string]struct{ at, want MakersAt }{
		"no such craft":   {MakersAt{View: LookUp, Craft: "swords", Country: "France"}, MakersAt{View: LookUp}},
		"no such country": {MakersAt{View: LookUp, Craft: makers.Ink, Country: "Atlantis"}, MakersAt{View: LookUp, Craft: makers.Ink}},
		"not where it is": {MakersAt{View: OneMaker, Maker: theMill, Craft: makers.Paper, Country: "France"}, MakersAt{View: OneMaker, Maker: theMill, Craft: makers.Paper}},
	} {
		d := opened(Page{Subject: Makers, Makers: c.at})
		d.Return(0)
		got := d.Page().Makers
		same(t, what, got.View == c.want.View && got.Maker == c.want.Maker && got.Craft.Or() == c.want.Craft.Or() && got.Country == c.want.Country, true)
	}
}

// FR-110: every maker of the lookup has a page that says who they are; every way of it leads to
// another and is no maker told of by what it sells.
func TestEveryLookedUp(t *testing.T) {
	t.Parallel()
	d := opened()
	alone, untold := 0, 0
	for _, m := range d.Lookup.All() {
		d.SeeMaker(m.ID)
		if !d.OnlyLooked() {
			continue
		}
		alone++
		of := d.TheLooked()
		if of.Words[0] == NoSentence {
			untold++
		}
		same(t, m.ID+" is told of", of.Life != "" && of.Role != "" && of.Facts[0].Value != "", true)
		same(t, m.ID+" is credited", strings.Contains(d.Head().Credit, "CC"), true)
		for i := range of.Also {
			d.SeeMaker(m.ID)
			at := d.Page()
			d.SeeFromLooked(i)
			same(t, m.ID+" leads on", d.Page() != at, true)
		}
	}
	same(t, "beside the first list", alone, len(d.Lookup.All())-len(d.Desk.Makers.All()))
	same(t, "some have facts only", untold > 0 && untold < alone, true)
}

package application

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"

	"scribarium/internal/domain/makers"
)

// Said of the lookup.
const (
	LookupTitle   = "Look up a maker"
	ChooseTitle   = "Choose a country"
	AllCountries  = "All countries"
	UnderBoth     = "A maker that worked in two countries stands under both."
	lookupCredit  = "Names and dates: Wikipedia, CC BY-SA 4.0; Wikidata, CC0 1.0."
	countryCredit = "Countries of today: set for this app from Wikidata, CC0 1.0 and from each article."
)

// crafts are what a craft is called on its choice and what its makers are called.
var crafts = map[makers.Craft]struct{ name, makers string }{
	makers.Paper: {"Paper", "Paper makers"}, makers.Ink: {"Ink", "Ink makers"}, makers.Pens: {"Pens", "Pen makers"},
	makers.Pencils: {"Pencils", "Pencil makers"}, makers.Typewriters: {"Typewriters", "Typewriter makers"}, makers.Other: {"Other", "Other makers"},
}

// MakersOf is what the makers of a craft are called.
func MakersOf(craft makers.Craft) string { return crafts[craft].makers }

// withThe are the countries whose names have the word before them in a sentence.
var withThe = []string{"Czech Republic", "Netherlands", "Philippines", "United Kingdom", "United States"}

// inCountry is the words for where, with a space before them; none for any country.
func inCountry(name string) string {
	switch {
	case name == "":
		return ""
	case slices.Contains(withThe, name):
		return " in the " + name
	}
	return " in " + name
}

// looked says that the page of the maker showing was opened from the lookup or stands in it alone.
func (d *Desk) looked() bool { return d.page.Makers.Looked || d.onlyLooked() }

// onlyLooked says that the maker showing is in the lookup and not among the makers told of in the
// order they lived.
func (d *Desk) onlyLooked() bool { return d.Makers.One(d.page.Makers.Maker) == nil }

// craft is the one the lookup shows: the one chosen, paper at the start. On the page of a maker of
// others it is the first of theirs.
func (d *Desk) craft() makers.Craft {
	at := d.page.Makers
	if at.View == OneMaker {
		if m := d.maker(); !slices.Contains(m.Crafts, at.Craft) {
			return m.Crafts[0]
		}
	}
	return at.Craft.Or()
}

// lookedUp are the makers the lookup lists.
func (d *Desk) lookedUp() []*makers.Maker { return d.Lookup.In(d.craft(), d.page.Makers.Country) }

// LookUp opens the lookup at the craft last chosen, in every country.
func (d *Desk) LookUp() { d.LookUpIn(d.page.Makers.Craft.Or(), "") }

// LookUpPaper opens it at the makers of paper; LookUpInk at those of ink.
func (d *Desk) LookUpPaper() { d.LookUpIn(makers.Paper, "") }
func (d *Desk) LookUpInk()   { d.LookUpIn(makers.Ink, "") }

// LookUpIn opens it at a craft and a country; an empty country is any. The maker last looked at
// stays, so the list can open where they stand.
func (d *Desk) LookUpIn(craft makers.Craft, country string) {
	d.page.Subject = Makers
	d.page.Makers = MakersAt{View: LookUp, Maker: d.page.Makers.Maker, Craft: craft, Country: country}
}

// PickCraft changes the craft and leaves the country (FR-108).
func (d *Desk) PickCraft(i int) { d.LookUpIn(makers.Crafts[i], d.page.Makers.Country) }

// ChooseCountry goes to the page of the countries; PickCountry back to the list at the one in
// place i, of which the first is all of them; BackToLookup as it was.
func (d *Desk) ChooseCountry() { d.page.Makers.View = PickLand }
func (d *Desk) BackToLookup()  { d.page.Makers.View = LookUp }
func (d *Desk) PickCountry(i int) {
	country := ""
	if i > 0 {
		country = d.Lookup.Lands(d.craft())[i-1].Name
	}
	d.LookUpIn(d.craft(), country)
}

// InCountry lists the makers of the craft in a country.
func (d *Desk) InCountry(name string) { d.LookUpIn(d.craft(), name) }

// AnyCountry lists the makers of the craft in every country again.
func (d *Desk) AnyCountry() { d.LookUpIn(d.craft(), "") }

// SeeLooked opens the page of the maker in place i of the list.
func (d *Desk) SeeLooked(i int) { d.openLooked(d.lookedUp()[i].ID) }

// openLooked opens a maker's page from the lookup, which goes back to every country where the maker
// worked in another than the one it shows.
func (d *Desk) openLooked(id string) {
	at := &d.page.Makers
	if !slices.Contains(d.Lookup.One(id).Countries, at.Country) {
		at.Country = ""
	}
	at.Craft, at.View, at.Maker, at.Looked = d.craft(), OneMaker, id, true
}

// stepLooked goes round the list a page was opened from (FR-113).
func (d *Desk) stepLooked(n int) {
	of := d.lookedUp()
	at := slices.IndexFunc(of, func(m *makers.Maker) bool { return m.ID == d.page.Makers.Maker })
	d.openLooked(of[(at+n+len(of))%len(of)].ID)
}

// LookedCard is a maker in the list. Shorter is Under with less said, for where that has no room;
// Letter is the one they stand under.
type LookedCard struct{ Name, Under, Shorter, Letter string }

// LookupPage is the list of the makers of a craft (FR-104). Last is the place of the maker last
// looked at; the first where that is none of them.
type LookupPage struct {
	Crafts  []atlas.Option
	Bar     string
	Of      []LookedCard
	Country string // empty for any
	Last    int
}

// TheLookup is that page. A craft with no maker in the country is no choice (FR-109).
func (d *Desk) TheLookup() LookupPage {
	of, craft, country := d.lookedUp(), d.craft(), d.page.Makers.Country
	page := LookupPage{Bar: fmt.Sprintf("%s%s: %d, A to Z", MakersOf(craft), inCountry(country), len(of)), Country: country}
	for i, c := range makers.Crafts {
		if n := len(d.Lookup.In(c, country)); n > 0 {
			page.Crafts = append(page.Crafts, atlas.Option{Name: crafts[c].name, Count: n, On: c == craft, At: i})
		}
	}
	for i, m := range of {
		if m.ID == d.page.Makers.Maker {
			page.Last = i
		}
		page.Of = append(page.Of, cardIn(m, country))
	}
	return page
}

// cardIn is a maker in a list of a country, which need not name it again.
func cardIn(m *makers.Maker, country string) LookedCard {
	years := yearsOf(m)
	lands := slices.DeleteFunc(slices.Clone(m.Countries), func(c string) bool { return c == country })
	card := LookedCard{Name: m.Filed, Under: years, Shorter: years, Letter: makers.Initial(m)}
	if len(lands) == 0 {
		return card
	}
	also := ""
	if country != "" {
		also = "also "
	}
	card.Under = years + "; " + also + strings.Join(lands, ", ")
	if len(lands) > 1 {
		card.Shorter = fmt.Sprintf("%s; %d countries", years, len(lands))
	}
	return card
}

var (
	// dayAndMonth is a month before a year, with a day of it before that where one is given.
	dayAndMonth = regexp.MustCompile(`\b(\d{1,2} )?(January|February|March|April|May|June|July|August|September|October|November|December) `)
	firstToLast = regexp.MustCompile(`^(?:born|founded|paper since|made from) (.*), (?:died|ended) `)
)

// yearsOf is when somebody lived or a firm worked, with no day.
func yearsOf(m *makers.Maker) string {
	return firstToLast.ReplaceAllString(dayAndMonth.ReplaceAllString(livedOf(m), ""), "$1 to ")
}

// CountriesPage is the choice of one (FR-108).
type CountriesPage struct {
	Bar string
	Of  []atlas.Option
}

// TheCountries is that page: all of them first.
func (d *Desk) TheCountries() CountriesPage {
	craft, country := d.craft(), d.page.Makers.Country
	page := CountriesPage{
		Bar: MakersOf(craft) + ", by the country of today they worked in",
		Of:  []atlas.Option{{Name: AllCountries, Count: len(d.Lookup.In(craft, "")), On: country == ""}},
	}
	for i, l := range d.Lookup.Lands(craft) {
		page.Of = append(page.Of, atlas.Option{Name: l.Name, Count: l.Of, On: l.Name == country, At: i + 1})
	}
	return page
}

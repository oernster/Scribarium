package application

import (
	"slices"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/text"

	"scribarium/internal/domain/desk"
)

// UsedThing is what a session was written with of a sort: Label is the sort's name.
type UsedThing struct {
	Label string
	Name  Named
}

// SessionLine is a session in a list (FR-091). Said are the words chosen, empty where none were.
type SessionLine struct {
	Number     int
	Date, Said string
	Stars      int
	Used       [desk.Sorts]UsedThing
	// Sample are the strokes of its first page with any.
	Sample func() []ink.Stroke
}

// ThingLine is a pen, an ink or a paper in a list. Tip is blank where nothing is said of it.
type ThingLine struct {
	Number          int
	Name, Kind, Tip Named
	Since, Sessions string
}

// Hint is a way to start, on a list with nothing in it.
type Hint struct{ Head, Words string }

// MyDeskPage is a list (FR-090, FR-091): the sessions where Sessions says so, else the things of
// Sort. None is said with the hints in place of an empty one; Empty says that nothing at all is on
// the desk. Chosen is the line of the one last looked at and Note what the reader has to know.
type MyDeskPage struct {
	Sessions   bool
	Sort       desk.Sort
	Written    []SessionLine
	Things     []ThingLine
	Chosen     int
	None, Note string
	Hints      []Hint
	Empty      bool
}

// DeskTabs are the lists by name, the sessions first and then each sort.
func DeskTabs() []string {
	out := []string{"Sessions"}
	for _, s := range owned {
		out = append(out, s.many)
	}
	return out
}

// AddLabel is what the button that adds one of a sort says.
func AddLabel(of desk.Sort) string { return "Add " + owned[of].a }

// TheDesk is the list showing.
func (d *Desk) TheDesk() MyDeskPage {
	at := d.deskAt()
	p := MyDeskPage{Sessions: at.View == MySessions, Sort: at.Sort}
	all := d.mine.sessions.Entries()
	if p.Sessions {
		for _, s := range all {
			p.Written = append(p.Written, d.sessionLine(s))
		}
		p.Chosen = max(0, slices.IndexFunc(p.Written, func(l SessionLine) bool { return l.Number == at.Session }))
	} else {
		for _, t := range d.thingsOf(at.Sort) {
			p.Things = append(p.Things, d.thingLine(t))
		}
		p.Chosen = max(0, slices.IndexFunc(p.Things, func(l ThingLine) bool { return l.Number == at.Thing }))
	}
	p.Empty = len(all) == 0 && !slices.ContainsFunc(d.mine.things.Entries(), func(t desk.Thing) bool { return !t.Gone })
	if d.mine.things.Lost() || d.mine.sessions.Lost() {
		p.Note = notRead
	}
	adding := Hint{"Add a pen, an ink or a paper", "Its name, its kind, its maker, its nib or tip, the date and a note by hand."}
	writing := Hint{"Write down a session", "The pen, the ink and the paper you used, how it wrote and a sample by hand."}
	switch {
	case p.Empty:
		p.None, p.Hints = "Nothing is on your desk yet.", []Hint{adding, writing}
	case p.Sessions && len(p.Written) == 0:
		p.None, p.Hints = "No session is written down yet.", []Hint{writing}
	case !p.Sessions && len(p.Things) == 0:
		p.None, p.Hints = noneYet(at.Sort), []Hint{adding}
	}
	return p
}

func noneYet(of desk.Sort) string { return "No " + owned[of].one + " is on your desk yet." }

func (d *Desk) sessionLine(s desk.Session) SessionLine {
	return SessionLine{Number: s.N, Date: s.Date.Format(dayForm), Said: said(s), Stars: s.Said[desk.Stars], Used: d.usedIn(s),
		Sample: func() []ink.Stroke { return d.sample(s.N) }}
}

// usedIn is what a session was written with.
func (d *Desk) usedIn(s desk.Session) (out [desk.Sorts]UsedThing) {
	for of, n := range s.Used {
		out[of] = UsedThing{Label: text.Capital(owned[of].one), Name: Named{Else: notUsed}}
		if t, has := d.kept(n); has {
			out[of].Name = nameOf(t)
		}
	}
	return out
}

// sample are the strokes of a session's first page with any, read once until it is written in
// again.
func (d *Desk) sample(number int) []ink.Stroke {
	of, known := d.mine.written[number]
	if !known {
		b, err := d.own.Samples.Read(number)
		if err != nil {
			d.mine.log.Printf("reading a sample: %v", err)
		}
		of = atlas.FirstWritten(b)
		d.mine.written[number] = of
	}
	return of
}

func (d *Desk) sessionsWith(t desk.Thing) []desk.Session {
	return desk.With(d.mine.sessions.Entries(), t.N)
}

func (d *Desk) thingLine(t desk.Thing) ThingLine {
	return ThingLine{Number: t.N, Name: namedOr(t.Name, unnamed), Kind: kindOf(t.Kind, "kind "+NotSaid), Tip: Named{Words: t.Tip},
		Since: "kept since " + t.Since.Format(dayForm), Sessions: sessionsCounted(len(d.sessionsWith(t)))}
}

// Fact is something said of a thing, with its label.
type Fact struct {
	Label string
	Value Named
}

// ThingPage is a pen, an ink or a paper with its note and the sessions it was used in. Asks is
// what goes with it, once its deletion is asked for (FR-093).
type ThingPage struct {
	One, With  string // the sort's name and the heading over the sessions
	Name       Named
	Facts      []Fact
	Note       []ink.Stroke
	Sessions   []SessionLine
	Asks       string
	WithThings []desk.Sort // what of each session is shown: the other sorts
}

// TheThing is that page.
func (d *Desk) TheThing() ThingPage {
	at := d.deskAt()
	t, _ := d.thing(at.Thing)
	of := d.sessionsWith(t)
	p := ThingPage{One: owned[t.Sort].one, Name: namedOr(t.Name, unnamed), With: "Sessions with this " + owned[t.Sort].one + ": " + atlas.Count(len(of)),
		Facts: []Fact{{"Kind", kindOf(t.Kind, NotSaid)}, {"Maker", namedOr(t.Maker, NotSaid)}}}
	if t.Sort == desk.Pen {
		p.Facts = append(p.Facts, Fact{tipLabel, namedOr(t.Tip, NotSaid)})
	}
	p.Facts = append(p.Facts, Fact{sinceLabel, Named{Else: t.Since.Format(dayForm)}})
	for _, s := range of {
		p.Sessions = append(p.Sessions, d.sessionLine(s))
	}
	for s := range desk.Sorts {
		if s != t.Sort {
			p.WithThings = append(p.WithThings, s)
		}
	}
	b, err := d.mine.notes.Read(thingKey(t.N))
	if err != nil {
		d.mine.log.Printf("reading a note: %v", err)
	}
	p.Note = atlas.FirstWritten(b)
	if at.View == DeletingThing {
		if p.Asks = goesWith(len(p.Note) > 0, len(of)); d.mine.refused {
			p.Asks = notDeleted
		}
	}
	return p
}

// ChoosingPage is the reader's own things of a sort to choose from for a session. Add is what the
// button that adds another says; Chosen is the line of the one chosen, -1 for none. None is said
// where there are none to choose from.
type ChoosingPage struct {
	Things []ThingLine
	Chosen int
	Sort   desk.Sort
	Add    string
	None   string
}

// TheChoosing is that page.
func (d *Desk) TheChoosing() ChoosingPage {
	at := d.deskAt()
	s, _ := d.session()
	p := ChoosingPage{Sort: at.Sort, Add: AddLabel(at.Sort)}
	for _, t := range d.thingsOf(at.Sort) {
		p.Things = append(p.Things, d.thingLine(t))
	}
	p.Chosen = slices.IndexFunc(p.Things, func(l ThingLine) bool { return l.Number == s.Used[at.Sort] })
	if len(p.Things) == 0 {
		p.None = noneYet(at.Sort)
	}
	return p
}

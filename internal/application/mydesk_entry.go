package application

import (
	"slices"

	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/letters"

	"scribarium/internal/domain/desk"
	"scribarium/internal/domain/matter"
)

// DeskBox is a box of an entry that is written in by hand or typed in.
type DeskBox int

const (
	NameBox DeskBox = iota
	MakerBox
	TipBox  // of a pen alone
	KindBox // the reader's own words for a kind
	DeskBoxes
)

const (
	tipLabel   = "Nib or tip"
	sinceLabel = "Kept since"
)

// boxLabels are the names of the boxes; hints stand beside them.
var (
	boxLabels = [DeskBoxes]string{"Name", "Maker", tipLabel, "None of these"}
	boxHints  = [DeskBoxes]string{MakerBox: "if you know it", KindBox: "in your own words"}
)

// typing is the title of the page the words of a box are typed on.
func (b DeskBox) typing(of desk.Sort) string {
	if b == KindBox {
		return "What kind of " + owned[of].one + " is it?"
	}
	return boxLabels[b] + " of your " + owned[of].one
}

// draft is a thing being added or changed: kind and group are what is chosen on the page of the
// kinds before it is used, box and typed what is on the keyboard. from is where it was started
// and lost says that it could not be saved.
type draft struct {
	thing desk.Thing
	from  MyDeskAt
	kind  desk.Kind
	group int
	box   DeskBox
	typed string
	lost  bool
}

func (e *draft) title() string {
	if e.thing.N == 0 {
		return AddLabel(e.thing.Sort)
	}
	return "Change your " + owned[e.thing.Sort].one
}

// words are those in a box.
func (e *draft) words(b DeskBox) *ink.Words {
	return [DeskBoxes]*ink.Words{&e.thing.Name, &e.thing.Maker, &e.thing.Tip, &e.kind.Own}[b]
}

// put puts words in a box. The reader's own words for a kind stand in place of one that was
// chosen.
func (e *draft) put(b DeskBox, w ink.Words) {
	if *e.words(b) = w; b == KindBox && !w.Empty() {
		e.kind.ID, e.kind.Name = "", ""
	}
}

// AddThing starts one of a sort, kept since today; ChangeThing changes the one showing.
func (d *Desk) AddThing(of desk.Sort) {
	d.enter(desk.Thing{Sort: of, Since: d.own.Today()})
}

func (d *Desk) ChangeThing() {
	t, _ := d.thing(d.page.MyDesk.Thing)
	d.enter(t)
}

func (d *Desk) enter(t desk.Thing) {
	at := &d.page.MyDesk
	d.mine.draft = &draft{thing: t, from: *at}
	at.View = EnteringThing
}

// EntryBox is a box of the entry.
type EntryBox struct {
	Label, Hint string
	Words       ink.Words
}

// EntryPage is a thing being entered (FR-090). Since are the day, the month and the year; Lost is
// said over it where it could not be saved, with what was entered still there (FR-094).
type EntryPage struct {
	Boxes        []EntryBox
	Kind         Named
	HowKind      string
	SinceLabel   string
	Since        [3]string
	Says, Lost   string
	Keeps, Drops string // what the buttons say
}

// TheEntry is that page.
func (d *Desk) TheEntry() EntryPage {
	e := d.mine.draft
	p := EntryPage{Kind: kindOf(e.thing.Kind, NotSaid), HowKind: "Tap to choose another kind or to give one of your own.", SinceLabel: sinceLabel,
		Since: [3]string{e.thing.Since.Format("2"), e.thing.Since.Format("Jan"), e.thing.Since.Format("2006")}, Keeps: "Save", Drops: "Leave it as it was"}
	for _, b := range d.BoxesShowing() {
		p.Boxes = append(p.Boxes, e.shown(b))
	}
	if e.thing.N == 0 {
		p.Drops, p.Says = "Do not add", "Your note is written on its own page, once the "+owned[e.thing.Sort].one+" is on your desk."
	}
	if e.lost {
		p.Lost, p.Keeps = notKept, "Try again"
	}
	return p
}

func (e *draft) shown(b DeskBox) EntryBox { return EntryBox{boxLabels[b], boxHints[b], *e.words(b)} }

// BoxesShowing are the boxes on the page showing; none on any but those of an entry.
func (d *Desk) BoxesShowing() []DeskBox {
	if d.page.Subject != MyDesk {
		return nil
	}
	switch d.DeskView() {
	case EnteringThing:
		if d.mine.draft.thing.Sort == desk.Pen {
			return []DeskBox{NameBox, MakerBox, TipBox}
		}
		return []DeskBox{NameBox, MakerBox}
	case ChoosingKind:
		return []DeskBox{KindBox}
	}
	return nil
}

// WordsIn are what is in a box of the entry; WriteIn puts what the pen wrote there and answers
// whether something else on the page looks different for it.
func (d *Desk) WordsIn(b DeskBox) ink.Words { return *d.mine.draft.words(b) }

func (d *Desk) WriteIn(b DeskBox, w ink.Words) (alters bool) {
	e := d.mine.draft
	empty, id := e.words(b).Empty(), e.kind.ID
	e.put(b, w)
	return e.words(b).Empty() != empty || e.kind.ID != id
}

func (d *Desk) ClearBox(b DeskBox) { d.mine.draft.put(b, ink.Words{}) }

// WordsPage is the page the words of a box are typed on.
type WordsPage struct{ Typed, Says string }

// TypeBox goes to it for a box and TypeKey answers a key of it; PutTyped has the words typed in
// the box and LeaveTyping leaves that as it was.
func (d *Desk) TypeBox(b DeskBox) {
	e := d.mine.draft
	e.box, e.typed = b, e.words(b).Typed
	d.page.MyDesk.View = TypingWords
}

func (d *Desk) TypeKey(types string, deletes bool) {
	const most = 32 // as many as the box and the page they are typed on hold
	d.mine.draft.typed = letters.Entered(d.mine.draft.typed, types, deletes, most)
}

// TheWords is that page.
func (d *Desk) TheWords() WordsPage {
	e := d.mine.draft
	if len(e.words(e.box).Strokes) > 0 {
		return WordsPage{e.typed, "What you type takes the place of what you wrote by hand."}
	}
	return WordsPage{e.typed, "You can write it with the pen in its box as well."}
}

func (d *Desk) PutTyped() {
	e := d.mine.draft
	e.put(e.box, e.words(e.box).Typing(e.typed))
	d.LeaveTyping()
}

func (d *Desk) LeaveTyping() {
	d.page.MyDesk.View = EnteringThing
	if d.mine.draft.box == KindBox {
		d.page.MyDesk.View = ChoosingKind
	}
}

// DatePart is a part of a date that has arrows of its own.
type DatePart int

const (
	DayPart DatePart = iota
	MonthPart
	YearPart
)

const monthsInAYear = 12

// MoveSince moves a part of the day the thing is kept since by n.
func (d *Desk) MoveSince(of DatePart, n int) {
	t := &d.mine.draft.thing.Since
	*t = [...]func() dates.Date{
		DayPart: func() dates.Date { return t.AddDays(n) }, MonthPart: func() dates.Date { return t.AddMonths(n) },
		YearPart: func() dates.Date { return t.AddMonths(n * monthsInAYear) },
	}[of]()
}

// SaveThing keeps what was entered: a new thing is used in the session it was added for, else its
// page shows. Where it cannot be kept the page stays with all that was entered (FR-094).
func (d *Desk) SaveThing() {
	e := d.mine.draft
	kept, _, saved := d.mine.things.Keep(e.thing, e.thing.Since)
	if e.lost = !saved; e.lost {
		return
	}
	d.mine.draft = nil
	if d.page.MyDesk = e.from; e.from.View == ChoosingThing {
		d.use(kept.N)
		return
	}
	d.SeeThing(kept.N)
}

// LeaveEntry lets go of what was entered and goes back to where it was started.
func (d *Desk) LeaveEntry() { d.page.MyDesk, d.mine.draft = d.mine.draft.from, nil }

// kindGroups are the kinds a thing of a sort may be said to be, group by group, with the group
// that shows where none is chosen yet.
func (d *Desk) kindGroups(of desk.Sort) (out []kindGroup, usual int) {
	switch of {
	case desk.Ink:
		for g := range matter.InkGroups {
			add := kindGroup{name: g.String()}
			for _, i := range d.Inks.Of(g) {
				add.kinds = append(add.kinds, desk.Kind{ID: i.ID, Name: i.Title})
			}
			out = append(out, add)
		}
		return out, int(matter.Modern)
	case desk.Paper:
		for g := range matter.SurfaceGroups {
			add := kindGroup{name: g.String()}
			for _, s := range d.Surfaces.Of(g) {
				add.kinds = append(add.kinds, desk.Kind{ID: s.ID, Name: s.Title})
			}
			out = append(out, add)
		}
		return out, int(matter.Paper)
	}
	for _, f := range d.Collection.Families.All() {
		if slices.Contains(notToWriteWith, f.ID) {
			continue
		}
		if f.ID == usualFamily {
			usual = len(out)
		}
		add := kindGroup{name: f.Name}
		for _, k := range d.Collection.KindsOf(f.ID) {
			add.kinds = append(add.kinds, desk.Kind{ID: k.ID, Name: k.Name})
		}
		out = append(out, add)
	}
	return out, usual
}

// KindsPage is the kinds a thing may be said to be. Chosen is the place of the one chosen among
// those of the group showing, -1 for none.
type KindsPage struct {
	Groups, Kinds []string
	Group, Chosen int
	Own           EntryBox
}

// ChooseKind goes to the kinds, at the one that is said now.
func (d *Desk) ChooseKind() {
	e := d.mine.draft
	groups, usual := d.kindGroups(e.thing.Sort)
	e.kind, e.group = e.thing.Kind, usual
	for i, g := range groups {
		if slices.ContainsFunc(g.kinds, func(k desk.Kind) bool { return k.ID == e.kind.ID }) {
			e.group = i
		}
	}
	d.page.MyDesk.View = ChoosingKind
}

// TheKinds is that page.
func (d *Desk) TheKinds() KindsPage {
	e := d.mine.draft
	groups, _ := d.kindGroups(e.thing.Sort)
	p := KindsPage{Group: e.group, Chosen: -1, Own: e.shown(KindBox)}
	for _, g := range groups {
		p.Groups = append(p.Groups, g.name)
	}
	for i, k := range groups[e.group].kinds {
		if p.Kinds = append(p.Kinds, k.Name); k.ID == e.kind.ID {
			p.Chosen = i
		}
	}
	return p
}

// SeeKinds shows the kinds of a group; TakeKind chooses one of them in place of the reader's own
// words.
func (d *Desk) SeeKinds(group int) { d.mine.draft.group = group }

func (d *Desk) TakeKind(i int) {
	e := d.mine.draft
	groups, _ := d.kindGroups(e.thing.Sort)
	e.kind = groups[e.group].kinds[i]
}

// UseKind says that the thing is what was chosen; LeaveKind leaves it as it was.
func (d *Desk) UseKind() {
	d.mine.draft.thing.Kind = d.mine.draft.kind
	d.LeaveKind()
}

func (d *Desk) LeaveKind() { d.page.MyDesk.View = EnteringThing }

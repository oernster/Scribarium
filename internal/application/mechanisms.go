package application

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"

	"scribarium/internal/domain/mechanisms"
)

// MechanismsView is a page of this subject. What is kept has its number, so a new one goes at
// the end.
type MechanismsView int

const (
	AllMechanisms MechanismsView = iota
	OneMechanism
	mechanismsViews
)

// MechanismsAt is where the reader is among the mechanisms. Mechanism is the ID of the one last
// looked at, Stage the one of its stages showing, from 0.
type MechanismsAt struct {
	View      MechanismsView
	Mechanism string
	Stage     int
}

const (
	mechanismsDrawn = "Drawn for Scribarium. Each mechanism's page names the sources of its words and of its drawing."
	aMechanism      = "Mechanism"
	// ofAMechanism comes before the ID of one in the key of its notebook.
	ofAMechanism = "mechanism-"
)

// mechanismsTopic is the desk as this subject uses it.
type mechanismsTopic struct{ ofSubject }

// one is the mechanism whose page shows; nil on the list.
func (t mechanismsTopic) one() *mechanisms.Mechanism {
	if t.page.Mechanisms.View == AllMechanisms {
		return nil
	}
	return t.Mechanisms.One(t.page.Mechanisms.Mechanism)
}

func (t mechanismsTopic) Heading() string {
	if m := t.one(); m != nil {
		return m.Name
	}
	return t.of.String()
}

// Called tells the stages of one mechanism apart among the bookmarks.
func (t mechanismsTopic) Called() string {
	if m := t.one(); m != nil && t.stages(m.ID) > 0 {
		return fmt.Sprintf("%s, stage %d", m.Name, t.page.Mechanisms.Stage+1)
	}
	return t.Heading()
}

func (t mechanismsTopic) Basis() string { return schematic }

func (t mechanismsTopic) Credits() string {
	if m := t.one(); m != nil {
		return creditOfMechanism(m)
	}
	return mechanismsDrawn
}

func (t mechanismsTopic) Reading() string {
	if m := t.one(); m != nil {
		return credits.Article(m.Name, wordsOfMechanism(m))
	}
	return ""
}

func (t mechanismsTopic) Mend(p *Page) {
	at := &p.Mechanisms
	if at.View < 0 || at.View >= mechanismsViews || at.View == OneMechanism && t.Mechanisms.One(at.Mechanism) == nil {
		at.View = AllMechanisms
	}
	if at.Stage < 0 || at.Stage >= t.stages(at.Mechanism) {
		at.Stage = 0
	}
}

func (t mechanismsTopic) Enter() { t.page.Mechanisms.View = AllMechanisms }
func (t mechanismsTopic) Lead()  { t.Enter() }

// Step goes to the stage so many on; the last leads to the first (FR-032). What is drawn once
// has nowhere to go (FR-033).
func (t mechanismsTopic) Step(n int) {
	at := &t.page.Mechanisms
	if all := t.stages(at.Mechanism); at.View == OneMechanism && all > 0 {
		at.Stage = ((at.Stage+n)%all + all) % all
	}
}

func (t mechanismsTopic) Matter() (atlas.Thing, bool) {
	m := t.one()
	if m == nil {
		return atlas.Thing{}, false
	}
	return atlas.Thing{Key: ofAMechanism + m.ID, Name: m.Name, Sort: aMechanism}, true
}

// Entries are found by the names of their parts as well.
func (t mechanismsTopic) Entries() (out []atlas.Findable[Page]) {
	for _, m := range t.Mechanisms.All() {
		var parts []string
		for _, p := range m.Parts {
			parts = append(parts, p.Name)
		}
		out = append(out, atlas.Findable[Page]{
			Name: m.Name, Under: t.of.String(), Also: parts,
			Page: Page{Subject: Mechanisms, Mechanisms: MechanismsAt{View: OneMechanism, Mechanism: m.ID}},
		})
	}
	return out
}

func (t mechanismsTopic) Behind() (heading string, words []string) {
	words = []string{
		"Each mechanism is drawn for Scribarium. Those that go by stages follow the patents named here. A drawing explains; it is not to scale and not of any one maker's pen.",
		"The others have one still drawing each. No motion is claimed for them.",
	}
	var said []cited.Words
	for _, m := range t.Mechanisms.All() {
		said = append(said, wordsOfMechanism(&m)...)
		for _, d := range m.Drawn {
			words = append(words, m.Name+": drawn after "+d.Name+", "+d.Licence+", "+d.Address)
		}
	}
	return t.of.String(), append(words, credits.Sources(said)...)
}

// stages is how many a mechanism is set out in; 0 for one drawn once.
func (d *Desk) stages(id string) int {
	if of := d.Mechanisms.Drawing(id); of != nil {
		return len(of.Stages)
	}
	return 0
}

// wordsOfMechanism are all that is told of one: what it is, who made it and when, where sources
// differ about that, its parts, what it does and its other forms.
func wordsOfMechanism(m *mechanisms.Mechanism) []cited.Words {
	of := slices.Concat(m.Explains, m.History, m.Disputed)
	for _, p := range m.Parts {
		of = append(of, p.Words)
	}
	for _, s := range m.Steps {
		of = append(of, s.Words)
	}
	return append(of, m.Forms...)
}

// aPatent is the name of one as the data has it: its number, its inventors and its year.
var aPatent = regexp.MustCompile(`^United States patent ([\d,]+), (.+), (\d{4})$`)

// shortPatent is what a line of credits calls one.
const shortPatent = "US patent "

// creditOfMechanism is the line that names the sources of its page: the patents its drawing
// follows, the only one with its inventors, then those of its words.
func creditOfMechanism(m *mechanisms.Mechanism) string {
	line := "Drawn for Scribarium. "
	var after []string
	for _, d := range m.Drawn {
		name := d.Name
		if p := aPatent.FindStringSubmatch(name); p != nil {
			name = p[1] + " (" + p[3] + ")"
			if len(m.Drawn) == 1 {
				name = p[1] + " (" + p[2] + ", " + p[3] + ")"
			}
		}
		after = append(after, name)
	}
	switch n := len(after); n {
	case 0:
	case 1:
		line = "Drawing: after " + shortPatent + after[0] + ". "
	default:
		line = "Drawing: after US patents " + strings.Join(after[:n-1], ", ") + " and " + after[n-1] + ". "
	}
	words := wordsOfMechanism(m)
	for i, w := range words {
		if p := aPatent.FindStringSubmatch(w.From.Name); p != nil {
			words[i].From.Name = shortPatent + p[1]
		}
	}
	return line + "Words: " + credits.Line(words) + "."
}

// MechanismsPage is all of them, group by group (FR-030). Note says how many go by stages.
type MechanismsPage struct {
	Groups []MechanismGroup
	Note   string
}

// MechanismGroup are those of one sort.
type MechanismGroup struct {
	Name string
	Of   []MechanismCard
}

// MechanismCard is one of them: At is its place among all; Stages is 0 for one that is drawn
// once, whose drawing the painter has by its ID.
type MechanismCard struct {
	ID, Name   string
	At, Stages int
	Small      Works
}

// TheMechanisms is that page.
func (d *Desk) TheMechanisms() (of MechanismsPage) {
	of.Groups = make([]MechanismGroup, mechanisms.Groups)
	for g := range of.Groups {
		of.Groups[g].Name = mechanisms.Group(g).String()
	}
	staged, all := 0, d.Mechanisms.All()
	for _, m := range all {
		card := d.mechanismCard(m.ID)
		if card.Stages > 0 {
			staged++
		}
		of.Groups[m.Group].Of = append(of.Groups[m.Group].Of, card)
	}
	of.Note = fmt.Sprintf("%d of the %d go by stages, one tap apart.", staged, len(all))
	if staged < len(all) {
		of.Note += " The others have one drawing each."
	}
	return of
}

func (d *Desk) mechanismCard(id string) MechanismCard {
	card := MechanismCard{ID: id, Name: d.Mechanisms.One(id).Name, At: d.Mechanisms.Place(id), Stages: d.stages(id)}
	if card.Stages > 0 {
		card.Small = d.small(id)
	}
	return card
}

// OpenMechanism shows the one at a place among all.
func (d *Desk) OpenMechanism(at int) { d.SeeMechanism(d.Mechanisms.All()[at].ID) }

// The mechanisms on the front page's tile, from the top.
const (
	tilePiston = "piston_filler"
	tileLever  = "lever_filler"
	tileQuill  = "cut_quill"
)

// MechanismsTile is what the tile shows: two mechanisms at a stage and the cut quill, where that
// is in the app (FR-033).
type MechanismsTile struct {
	Drawn []Works
	Quill bool
}

func (d *Desk) mechanismsTile() MechanismsTile {
	of := MechanismsTile{Quill: d.Mechanisms.One(tileQuill) != nil}
	for _, id := range []string{tilePiston, tileLever} {
		if d.stages(id) > 0 {
			of.Drawn = append(of.Drawn, d.small(id))
		}
	}
	return of
}

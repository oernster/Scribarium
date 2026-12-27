package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Mechanisms is where the parts of the pages of this subject sit.
type Mechanisms struct {
	List  image.Rectangle // the groups
	NoteY int

	// Frame holds a drawing that goes by stages, Plate the drawing in it: PlateBeside where a part of
	// it stands larger beside it. FrameOnce holds a still drawing, Still being its place there.
	Frame, Plate, PlateBeside image.Rectangle
	FrameOnce, Still          image.Rectangle
	Words                     atlas.Column
	TitlePx                   int
	Leads                     atlas.Leads
	Earlier, Later            image.Rectangle
	Stage                     atlas.Column // X is its middle
	Read, ReadOnce            image.Rectangle
	CloserReach               int
}

func (g *Geometry) mechanisms() {
	const (
		listUnder, noteUnder  = 74, 116 // from the end of a page's parts
		arrowWide, tall       = 110, 96
		stageDown, inside     = 64, 6
		noteWide, noteTall    = 80, 54 // what the words under a drawing take
		plateDown, plateAside = 10, 16
		wideBar, tallBar      = 1284, 1842
	)
	end := g.End()
	m := &g.Mechanisms
	m.List, m.NoteY = image.Rect(g.edge(), atlas.PageTop, g.Width-g.edge(), end+listUnder), end+noteUnder
	split, read, bar := 1080, 1120, wideBar
	if g.Wide() {
		const wide, frame, once = 1040, 1112, 1230
		const stillDown, stillWide, stillTall, aside = 380, 1000, 412, 20
		m.Frame, m.FrameOnce = rect(g.edge(), atlas.PageTop, wide, frame), rect(g.edge(), atlas.PageTop, wide, once)
		m.Plate = image.Rect(m.Frame.Min.X+inside, m.Frame.Min.Y+plateDown, m.Frame.Max.X-inside, m.Frame.Max.Y-noteWide-inside)
		m.PlateBeside = m.Plate
		m.Still = rect(m.FrameOnce.Min.X+aside, m.FrameOnce.Min.Y+stillDown, stillWide, stillTall)
		const words, title, px, reach = 1000, 194, 40, 196
		m.Words, m.TitlePx, m.CloserReach = atlas.Column{X: read, Room: words, TitleY: title}, px, reach
	} else {
		split, read, bar = 960, 976, tallBar
		const frame, beside, wordsDown, px, reach = 940, 1000, 58, 42, 214
		const stillDown, stillWide, stillTall = 214, 1150, 472
		m.Frame = rect(g.edge(), atlas.PageTop, atlas.SideRoom, frame)
		m.FrameOnce = m.Frame
		m.Plate = image.Rect(m.Frame.Min.X+inside, m.Frame.Min.Y+plateDown, m.Frame.Max.X-inside, m.Frame.Max.Y-noteTall-inside)
		m.PlateBeside = m.Plate
		m.PlateBeside.Max.X = m.Plate.Min.X + beside
		m.Still = rect(m.Frame.Min.X+(m.Frame.Dx()-stillWide)/2, m.Frame.Min.Y+stillDown, stillWide, stillTall)
		m.Words, m.TitlePx, m.CloserReach = atlas.Column{X: g.edge(), Room: atlas.SideRoom, TitleY: m.Frame.Max.Y + wordsDown}, px, reach
	}
	m.Leads = g.Leads(m.Words.X, m.Words.Room)
	m.Earlier, m.Later = atlas.Ends(image.Rect(g.edge(), bar, split, bar+tall), arrowWide)
	m.Stage = atlas.Column{X: (g.edge() + split) / 2, Room: m.Later.Min.X - m.Earlier.Max.X - plateAside, TitleY: bar + stageDown}
	m.Read = image.Rect(read, bar, g.Width-g.edge(), bar+tall)
	m.ReadOnce = m.Read
	if !g.Wide() {
		m.ReadOnce.Min.X = g.edge()
	}
}

// MechanismGroup is where a group stands: its heading over its cards.
type MechanismGroup struct {
	Bar   image.Rectangle
	Cards []MechanismCard
}

// MechanismCard is where one stands: its drawing, then its name about the baseline TitleY, in the
// middle of its room or from the left of it. UnderY is the baseline of what stands under the name; 0
// for right under it.
type MechanismCard struct {
	Box, Art image.Rectangle
	Name     atlas.Column
	Middle   bool
	UnderY   int
}

// Between two groups.
const groupGap = 16

// MechanismGroups are the places of groups with so many cards each. One with none has no place.
func (g *Geometry) MechanismGroups(counts []int) []MechanismGroup {
	if g.Wide() {
		return g.lyingGroups(counts)
	}
	return g.standingGroups(counts)
}

// lyingGroups stand in lines, some two to a line, every card of a line as wide as the others but
// for the pencils, whose names are longer.
func (g *Geometry) lyingGroups(counts []int) []MechanismGroup {
	const (
		pencils, wider      = 3, 36
		inside, words       = 12, 150
		nameUp, underUp     = 74, 14
		aside, linesOfCards = 6, 4
	)
	out, list := make([]MechanismGroup, len(counts)), g.Mechanisms.List
	var lines [][]int
	for _, line := range [linesOfCards][]int{{0, 1}, {2}, {3, 4}, {5}} {
		var some []int
		for _, i := range line {
			if counts[i] > 0 {
				some = append(some, i)
			}
		}
		if len(some) > 0 {
			lines = append(lines, some)
		}
	}
	tall := (list.Dy() - len(lines)*atlas.HeadBar - (len(lines)-1)*groupGap) / len(lines)
	y := list.Min.Y
	for _, line := range lines {
		cards, more := 0, 0
		for _, i := range line {
			cards += counts[i]
		}
		if len(line) > 1 && line[0] == pencils {
			more = wider * counts[pencils]
		}
		free, x := list.Dx()-(len(line)-1)*groupGap-more, float64(list.Min.X)
		for _, i := range line {
			each := float64(free) / float64(cards)
			if more > 0 && i == pencils {
				each += wider
			}
			top := y + atlas.HeadBar
			out[i].Bar = image.Rect(int(x), y, int(x+each*float64(counts[i])), top)
			for n := range counts[i] {
				box := image.Rect(int(x+each*float64(n)), top, int(x+each*float64(n+1)), top+tall)
				out[i].Cards = append(out[i].Cards, MechanismCard{
					Box: box, Art: image.Rect(box.Min.X+inside, top+inside, box.Max.X-inside, box.Max.Y-words+inside),
					Name: atlas.Column{X: (box.Min.X + box.Max.X) / 2, Room: box.Dx() - aside, TitleY: box.Max.Y - nameUp}, Middle: true, UnderY: box.Max.Y - underUp,
				})
			}
			x += each*float64(counts[i]) + groupGap
		}
		y += atlas.HeadBar + tall + groupGap
	}
	return out
}

// inRows is how many cards stand in each row of a group: three, all of them where there are four
// at most.
func inRows(n int) (out []int) {
	const across, most = 3, 4
	if n > 0 && n <= most {
		return []int{n}
	}
	for ; n > 0; n -= across {
		out = append(out, min(n, across))
	}
	return out
}

// standingGroups stand one under another, their cards in rows.
func (g *Geometry) standingGroups(counts []int) []MechanismGroup {
	const inside, artDown, beside, aside, nameUp = 14, 12, 28, 33, 10
	art := [...]int{0, 330, 330, 176, 108} // how wide a drawing is by the cards in its row
	out, list, rows, some := make([]MechanismGroup, len(counts)), g.Mechanisms.List, 0, 0
	for _, n := range counts {
		if n > 0 {
			some++
		}
		rows += len(inRows(n))
	}
	tall := (list.Dy() - some*atlas.HeadBar - (some-1)*groupGap) / max(1, rows)
	y := list.Min.Y
	for i, n := range counts {
		if n == 0 {
			continue
		}
		out[i].Bar = image.Rect(list.Min.X, y, list.Max.X, y+atlas.HeadBar)
		y += atlas.HeadBar
		for _, k := range inRows(n) {
			for _, box := range atlas.Grid(image.Rect(list.Min.X, y, list.Max.X, y+tall), k, 1, 0) {
				out[i].Cards = append(out[i].Cards, MechanismCard{
					Box: box, Art: rect(box.Min.X+inside, y+artDown, art[k], tall-artDown-artDown),
					Name: atlas.Column{X: box.Min.X + art[k] + beside, Room: box.Dx() - art[k] - aside, TitleY: y + tall/2 - nameUp},
				})
			}
			y += tall
		}
		y += groupGap
	}
	return out
}

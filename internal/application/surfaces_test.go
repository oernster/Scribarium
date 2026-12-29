package application_test

import (
	"slices"
	"testing"

	. "scribarium/internal/application"
	"scribarium/internal/domain/matter"
)

// FR-060, FR-062: at least eighteen surfaces, each in one of four groups, with a licensed
// photograph or the words that none is held.
func TestTheSurfacesListed(t *testing.T) {
	t.Parallel()
	const least = 18
	d := opened()
	d.Show(Surfaces)
	var names []string
	pictured := 0
	for _, s := range d.Surfaces.All() {
		names = append(names, s.Title)
		if s.Picture != nil {
			pictured++
			same(t, "a licence for "+s.ID, s.Picture.Licence != "", true)
		}
	}
	same(t, "enough surfaces", len(names) >= least, true)
	matterListed(t, d.TheSurfaces(), names, pictured)
	d.SeeSurface("washi")
	d.First()
	same(t, "the group last looked at", d.TheSurfaces().Groups[d.TheSurfaces().Chosen].Name, matter.Paper.String())
}

// FR-061: papyrus has its words, says that no value of it is known by having none and leads to the
// reed pen, to carbon ink and to the surface near to it.
func TestOneSurface(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeSurface("papyrus")
	p := d.TheSurface()
	same(t, "its photograph", p.Key+": "+p.Caption+", "+p.Under, "papyrus: Bill of sale for a donkey, 126 AD, 19.3 × 7.2 cm")
	same(t, "its values", len(p.Measured), 0)
	reed := slices.IndexFunc(p.Wrote, func(w WroteOn) bool { return w.Name == "Reed pen" })
	same(t, "the reed pen's words", p.Wrote[reed].Words, "Reed pens were used for writing on papyrus, and were the most common writing implement in antiquity.")
	d.SeeWriter(reed)
	same(t, "it opens", d.Page().Collection.Kind, "reed-pen")
	same(t, "its ways on", slices.Equal(p.Also, []string{"Carbon ink", "Roman metal pen", "Potsherd or ostracon"}), true)
	d.SeeSurface("stone-paper")
	p = d.TheSurface()
	same(t, "a value", p.Measured[0], MeasuredRow{Name: "Density", Of: "stone paper", Value: p.Measured[0].Value, Under: "as the page states it; temperature not known"})
	same(t, "no photograph", p.Key+p.Caption+p.Under, "")
	d.SeeSurface("wood-pulp")
	const papers = 4
	same(t, "a row for each paper", len(d.TheSurface().Measured), papers)
}

// FR-061: every instrument that wrote on a surface is on its page, told of or among the ways on;
// so are its inks. Each of them opens.
func TestASurfaceLeadsOn(t *testing.T) {
	t.Parallel()
	d := opened()
	for at, s := range d.Surfaces.All() {
		d.SeeSurfaceAt(at)
		same(t, "the title", d.Head().Title, s.Title)
		p := d.TheSurface()
		names := slices.Clone(p.Also)
		for _, w := range p.Wrote {
			names = append(names, w.Name)
			same(t, "words for "+w.Name, w.Words != "", true)
		}
		for _, w := range s.Wrote {
			same(t, w.Kind+" on "+s.ID, slices.Contains(names, d.Collection.Kinds.One(w.Kind).Name), true)
		}
		for _, k := range d.Collection.On(s.ID) {
			same(t, k.ID+" on "+s.ID, slices.Contains(names, k.Name), true)
		}
		for _, i := range d.Inks.On(s.ID) {
			same(t, i.ID+" on "+s.ID, slices.Contains(p.Also, i.Title), true)
		}
		for j := range p.Wrote {
			d.SeeSurface(s.ID)
			d.SeeWriter(j)
			same(t, "an instrument opens", d.Page().Collection.View, OneKind)
		}
		for j, name := range p.Also {
			d.SeeSurface(s.ID)
			d.FollowSurface(j)
			same(t, name+" opens", d.Page().Subject == Surfaces && d.Page().Surfaces.Surface == s.ID, false)
		}
	}
}

// FR-006, FR-009, FR-014, FR-016: the arrows go round the surfaces; one is a thing to write notes
// on; all are found; one that is no longer built in opens the list.
func TestWhatTheSurfacesTell(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Surfaces)
	same(t, "the list has a notebook", d.Write() != nil, false)
	same(t, "the list has an article", d.Article(), "")
	d.Move(1)
	same(t, "the list has nothing to step to", d.Page().Surfaces.Surface, "")
	d.SeeSurfaceAt(0)
	d.Move(-1)
	all := d.Surfaces.All()
	last := all[len(all)-1]
	same(t, "the one before the first", d.Page().Surfaces.Surface, last.ID)
	same(t, "its article", d.Article(), last.Article)
	matterWritten(t, d, "surface/"+last.ID)
	for _, at := range []SurfacesAt{{View: -1}, {View: 9}, {View: OneSurface, Surface: "none"}} {
		d := opened(Page{Subject: Surfaces, Surfaces: at})
		d.Return(0)
		same(t, "one not built in", d.Page().Surfaces.View, AllSurfaces)
	}
	matterFound(t, d, Surfaces, len(all))
}

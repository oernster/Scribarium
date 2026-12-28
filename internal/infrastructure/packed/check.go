package packed

import (
	"errors"
	"fmt"
	"slices"

	"remarkablepro-common/domain/countries"

	"scribarium/internal/domain/collection"
	"scribarium/internal/domain/makers"
	"scribarium/internal/domain/matter"
	"scribarium/internal/domain/mechanisms"
	"scribarium/internal/domain/moments"
	"scribarium/internal/domain/science"
)

// names are those there are of one sort of thing.
type names map[string]bool

// of are the names of some things; an empty one stands for none, so that is always there.
func of[T any](all []T, name func(T) string) names {
	out := names{"": true}
	for _, v := range all {
		out[name(v)] = true
	}
	return out
}

// same is a name that is itself.
func same(s string) string { return s }

// faults are what is wrong with the lists.
type faults []error

// need is a fault for each name that who gives and there is none of.
func (f *faults) need(who string, there names, some ...string) {
	for _, n := range some {
		f.unless(there[n], who, n)
	}
}

// unless is a fault but where what who says holds.
func (f *faults) unless(holds bool, who, says string) {
	if !holds {
		*f = append(*f, fmt.Errorf("%w: %s names %q", ErrData, who, says))
	}
}

// check holds every name to what it names, those of mechanisms that will be left out as well.
func (l lists) check(lands *countries.Outlines) error {
	var f faults
	var (
		families = of(l.families, func(v collection.Family) string { return v.ID })
		kinds    = of(l.kinds, func(v collection.Kind) string { return v.ID })
		objects  = of(l.objects, func(v collection.Object) string { return v.ID })
		works    = of(l.mechanisms, func(v mechanisms.Mechanism) string { return v.ID })
		who      = of(l.makers, func(v makers.Maker) string { return v.ID })
		inks     = of(l.inks, func(v matter.Ink) string { return v.ID })
		surfaces = of(l.surfaces, func(v matter.Surface) string { return v.ID })
		why      = of(l.principles, func(v science.Principle) string { return v.ID })
		values   = of(l.values, func(v science.Value) string { return v.ID })
		tries    = of(Experiments, same)
		regions  = of(moments.Regions, same)
		sorts    = of(moments.Sorts, same)
	)
	for _, v := range l.families {
		f.need(v.ID, objects, v.Object)
	}
	for _, v := range l.kinds {
		f.unless(v.Family != "", v.ID, v.Family)
		f.unless(v.Picture == nil || v.Object == "" && v.Shows != "", v.ID, "a photograph beside an object or with no word for it")
		f.need(v.ID, families, v.Family)
		f.need(v.ID, objects, v.Object)
		f.need(v.ID, works, v.Mechanisms...)
		f.need(v.ID, inks, v.Inks...)
		f.need(v.ID, surfaces, v.Surfaces...)
	}
	for _, v := range l.objects {
		f.need(v.ID, families, v.Family)
		f.need(v.ID, kinds, v.Kind)
		f.need(v.ID, who, v.Makers...)
		f.unless(v.Country == "" || lands.Land(v.Country) != nil, v.ID, v.Country)
	}
	for _, v := range l.mechanisms {
		f.unless(v.Group >= 0 && v.Group < mechanisms.Groups, v.ID, "its group")
		d := l.drawings[v.ID]
		for _, s := range v.Steps {
			for _, n := range s.Stages {
				f.unless(d != nil && n > 0 && n <= len(d.Stages), v.ID, fmt.Sprintf("stage %d", n))
			}
		}
	}
	for _, v := range l.stills {
		f.unless(v.ID != "" && l.drawings[v.ID] == nil, "the list of stills", v.ID)
		f.need("the list of stills", works, v.ID)
	}
	for _, v := range l.moments {
		f.unless(v.Sort != "" && v.Region != "", v.ID, "no sort or no part of the world")
		f.need(v.ID, regions, v.Region)
		f.need(v.ID, sorts, v.Sort)
		f.need(v.ID, kinds, v.Kinds...)
		f.need(v.ID, who, v.Makers...)
	}
	for _, v := range l.makers {
		f.unless(slices.Contains([]makers.Sort{makers.Person, makers.Firm, makers.Legend}, v.Is), v.ID, string(v.Is))
		f.need(v.ID, kinds, v.Kinds...)
		f.need(v.ID, works, v.Mechanisms...)
	}
	made := of(makers.Crafts, func(c makers.Craft) string { return string(c) })
	once := names{}
	for _, v := range slices.Concat(l.makers, l.more) {
		f.unless(!once[v.ID], v.ID, "a maker twice")
		once[v.ID] = true
		f.unless(v.Filed != "" && len(v.Crafts) > 0 && len(v.Countries) > 0, v.ID, "nothing to look it up by")
		for _, c := range v.Crafts {
			f.unless(c != "", v.ID, "an empty craft")
			f.need(v.ID, made, string(c))
		}
	}
	for _, v := range l.more {
		f.unless(v.Is == makers.Person || v.Is == makers.Firm, v.ID, string(v.Is))
		f.unless(v.Record != nil || len(v.Words) > 0, v.ID, "no source")
	}
	for _, v := range l.inks {
		f.unless(v.Group >= 0 && v.Group < matter.InkGroups, v.ID, "its group")
		f.need(v.ID, surfaces, v.Surfaces...)
		f.need(v.ID, values, v.Measured...)
	}
	for _, v := range l.surfaces {
		f.unless(v.Group >= 0 && v.Group < matter.SurfaceGroups, v.ID, "its group")
		f.need(v.ID, surfaces, v.Near...)
		f.need(v.ID, values, v.Measured...)
		for _, w := range v.Wrote {
			f.need(v.ID, kinds, w.Kind)
		}
	}
	for _, v := range l.principles {
		f.unless(v.Group >= 0 && v.Group < science.Groups, v.ID, "its group")
		f.need(v.ID, why, v.Near...)
		f.need(v.ID, works, v.Mechanisms...)
		f.need(v.ID, inks, v.Inks...)
		f.need(v.ID, values, v.Measured...)
		f.need(v.ID, tries, v.Experiment)
	}
	return errors.Join(f...)
}

// leaveOut takes away each mechanism that is neither drawn by stages nor listed among the
// stills, with whatever leads to it (FR-033).
func (l *lists) leaveOut() {
	still := of(l.stills, func(s mechanisms.Still) string { return s.ID })
	out := func(id string) bool { return l.drawings[id] == nil && !still[id] }
	l.mechanisms = slices.DeleteFunc(l.mechanisms, func(m mechanisms.Mechanism) bool { return out(m.ID) })
	for i := range l.kinds {
		l.kinds[i].Mechanisms = slices.DeleteFunc(l.kinds[i].Mechanisms, out)
	}
	for i := range l.makers {
		l.makers[i].Mechanisms = slices.DeleteFunc(l.makers[i].Mechanisms, out)
	}
	for i := range l.principles {
		l.principles[i].Mechanisms = slices.DeleteFunc(l.principles[i].Mechanisms, out)
	}
}

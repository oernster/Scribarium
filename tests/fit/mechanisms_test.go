package fit

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/testkit/atlaskit"

	"scribarium/internal/application"
)

// FR-030: the page of all of them holds its words in both layouts.
func TestMechanismsFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Mechanisms)
		of := r.TheMechanisms()
		r.Letters("the page", of.Note+r.Head().Credit)
		r.Fits("mechanisms", r.p.Mechanisms(r.Head(), of))
	})
}

// FR-030, FR-033: a mechanism that is left out leaves its group in order, a group that is left out
// whole among them.
func TestMechanismsFitWithSomeLeftOut(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Mechanisms)
		of := r.TheMechanisms()
		of.Groups = slices.Clone(of.Groups)
		for i := range of.Groups {
			of.Groups[i].Of = slices.DeleteFunc(slices.Clone(of.Groups[i].Of), func(c application.MechanismCard) bool { return c.Stages == 0 })
		}
		r.Fits("those by stages alone", r.p.Mechanisms(r.Head(), of))
	})
}

// FR-031, FR-032, FR-033, FR-034, FR-035: the page of every mechanism at every one of its stages
// holds its words, whatever came of asking for its article.
func TestEveryMechanismFits(t *testing.T) {
	const ways = 4
	parted(t, ways, func(r rig, part int) {
		for i, m := range r.Mechanisms.All() {
			if i%ways != part {
				continue
			}
			r.SeeMechanism(m.ID)
			for n := range max(1, r.TheMechanism().Stages) {
				of := r.TheMechanism()
				words := of.Title + strings.Join(of.Said, "") + strings.Join(application.ItExplains[:], "") + r.Head().Credit
				for _, g := range of.Told {
					words += strings.Join(g, "")
				}
				for _, k := range of.Names {
					words += k.Words
				}
				r.Letters(m.ID, words)
				r.Fits(fmt.Sprintf("%s, stage %d", m.ID, n+1), r.p.Mechanism(r.Head(), of, atlaskit.Coming[n%len(atlaskit.Coming)]))
				r.Move(1)
			}
		}
	})
}

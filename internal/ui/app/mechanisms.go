package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"scribarium/internal/application"
	"scribarium/internal/ui/paint"
)

// mechanismsPainter draws the pages of this subject.
type mechanismsPainter interface {
	Mechanisms(h worded.Head, of application.MechanismsPage) atlas.Drawn
	Mechanism(h worded.Head, of application.MechanismPage, says string) atlas.Drawn
}

func (a *pages) mechanisms(p Painter, says string) atlas.Drawn {
	if a.desk.Page().Mechanisms.View == application.OneMechanism {
		return p.Mechanism(a.desk.Head(), a.desk.TheMechanism(), says)
	}
	return p.Mechanisms(a.desk.Head(), a.desk.TheMechanisms())
}

// mechanismsTap answers a tap on one of them.
func (a *pages) mechanismsTap(_ Painter, s atlas.Spot, _ image.Point) {
	switch s.Act {
	case paint.OpenMechanism:
		a.desk.OpenMechanism(s.At)
	case paint.FollowMechanism:
		a.desk.FollowMechanism(s.At)
	}
}

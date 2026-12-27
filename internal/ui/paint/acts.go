package paint

import (
	"slices"

	"remarkablepro-common/ui/atlas"

	"scribarium/internal/application"
)

// Where the acts of each subject's own pages start; they are beside those pages.
const (
	CollectionActs = atlas.Own + atlas.Each*iota
	ObjectActs     // an object's page and the objects side by side
	MechanismsActs
	TimelineActs
	MakersActs
	InksActs
	SurfacesActs
	ScienceActs
	LaboratoryActs
	MyDeskActs
	FrontActs
)

// SeeDay opens the page of the object of the day.
const SeeDay = FrontActs

// firsts are the foot's second control: from an inner page of a subject the way back to the one it
// opens on, from that one the way on to another subject.
var firsts = atlas.Firsts{Control: map[int]atlas.Control{}, Onward: map[int]atlas.Control{}}

func init() {
	for _, of := range []struct {
		from  application.Subject
		first string // what the page it opens on is called at the foot
		on    application.Subject
	}{
		{application.Collection, "Families", application.Mechanisms}, {application.Mechanisms, "Mechanisms", application.Collection},
		{application.Timeline, "Timeline", application.Makers}, {application.Makers, "Makers", application.Timeline},
		{application.Inks, "Inks", application.Surfaces}, {application.Surfaces, "Surfaces", application.Inks},
		{application.Science, "Science", application.Laboratory}, {application.Laboratory, "Experiments", application.Science},
		{application.MyDesk, "My desk", application.Laboratory},
	} {
		firsts.Control[int(of.from)] = atlas.Control{Label: of.first, Nav: atlas.NavFirst}
		firsts.Onward[int(of.from)] = atlas.Control{Label: of.on.String(), Act: atlas.Open, At: slices.Index(application.Subjects, of.on)}
	}
	firsts.Control[int(application.Mechanisms)] = atlas.ToList // its name has no room beside Notes on a page that stands
}

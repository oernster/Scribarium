package shot

import (
	"remarkablepro-common/ui/atlas/loop"

	"scribarium/internal/application"
	"scribarium/internal/ui/paint"
)

// shown is the object of the pictures; beside are the objects side by side: those the approved
// drawings show.
const shown = "cleveland-museum-of-art-1971-168"

var beside = []string{"the-metropolitan-museum-of-art-14-1-259", "rijksmuseum-ng-nm-9472", "rijksmuseum-ng-698-10"}

// objectShots are an object's page, the objects side by side and those to pick from.
func objectShots(add adds, p *paint.Painter, d *application.Desk) {
	d.SeeObject(shown)
	add("object", p.Object(d.Head(), d.TheObject()))
	d.SeeObject(beside[0])
	d.StartCompare()
	add("pick", p.Pick(d.Head(), d.ThePick(), loop.LastLookedAt))
	for _, id := range beside[1:] {
		d.PickFor(application.MostBeside)
		d.PickedObject(id)
	}
	add("compare", p.Compare(d.Head(), d.TheCompare(application.NothingAsked)))
}

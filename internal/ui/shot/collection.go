package shot

import (
	"slices"

	"scribarium/internal/application"
	"scribarium/internal/ui/paint"
)

// drawnChoice are the choices of the approved drawing, by their names under each heading.
var drawnChoice = [application.Parts][]string{
	application.ByFamily: {"Brushes", "Tools of the desk"}, application.ByRegion: {"East Asia"},
	application.ByCentury: {"18th", "19th"}, application.ByMuseum: {"The Metropolitan Museum of Art", "Cleveland Museum of Art"},
}

// chooses takes choices by their names; those that were taken it leaves out.
func chooses(d *application.Desk, of [application.Parts][]string) {
	for part, wanted := range of {
		for _, o := range d.TheChoices().Of[part] {
			if slices.Contains(wanted, o.Name) {
				d.Choose(application.Part(part), o.At)
			}
		}
	}
}

// collectionShots are the pages of this subject as their drawings have them, then those that say
// what is not there and the longest lists.
func collectionShots(add adds, p *paint.Painter, d *application.Desk) {
	const each = 12 // objects on a page
	d.Show(application.Collection)
	add("collection", p.Collection(d.Head(), d.TheCollection()))
	for name, id := range map[string]string{"family": application.Brushes, "family-many": "sticks-and-pencils"} {
		d.SeeFamily(id)
		add(name, p.Family(d.Head(), d.TheFamily()))
	}
	for name, id := range map[string]string{"kind": "quill", "kind-no-object": "lever", "kind-many": "fountain"} {
		d.SeeKind(id)
		add(name, p.Kind(d.Head(), d.TheKind(), ""))
	}
	d.SeeObjects(application.EveryObject)
	noticed := 0 // the last that is no original, as the drawing shows
	for i, o := range d.TheObjects().Of {
		if o.Notice != "" {
			noticed = i
		}
	}
	add("objects", p.Objects(d.Head(), d.TheObjects(), noticed/each))
	rooms := p.Geometry().Collection.Where.Rooms()
	d.SeeWhere(false)
	add("where-made", p.Where(d.Head(), d.TheWhere(rooms), 0))
	d.SeeLandAt(0)
	add("where-made-country", p.Where(d.Head(), d.TheWhere(rooms), 0))
	d.SeeWhere(true)
	add("where-made-off", p.Where(d.Head(), d.TheWhere(rooms), 0))
	d.StartChoosing()
	chooses(d, drawnChoice)
	add("choose", p.ChooseObjects(d.Head(), d.TheChoices(), 0))
	add("choose-museums", p.ChooseObjects(d.Head(), d.TheChoices(), 1))
	d.SeeObjects(application.TheChosen)
	add("objects-chosen", p.Objects(d.Head(), d.TheObjects(), 0))
	d.ClearChoices()
	chooses(d, [application.Parts][]string{application.ByFamily: {"Ball pens"}, application.ByCentury: {"15th"}})
	add("objects-none", p.Objects(d.Head(), d.TheObjects(), 0))
	d.ClearChoices()
}

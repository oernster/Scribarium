package shot

import (
	"scribarium/internal/application"
	"scribarium/internal/ui/paint"
)

// makersShots are the pages of this subject: the first of the list, the person the approved
// drawings show, a firm, the legend and the lookup.
func makersShots(add adds, p *paint.Painter, d *application.Desk) {
	d.Show(application.Makers)
	add("makers", p.Makers(d.Head(), d.TheMakers(), 0))
	for _, of := range []struct{ name, id string }{{"maker", "gray"}, {"firm", "sheaffer"}, {"legend", "meng-tian"}} {
		d.SeeMaker(of.id)
		add(of.name, p.Maker(d.Head(), d.TheMaker(), ""))
	}
	lookupShots(add, p, d)
}

// lookupShots are the pages of the lookup as the approved drawings have them.
func lookupShots(add adds, p *paint.Painter, d *application.Desk) {
	const later, germany = 4, "Germany"
	d.LookUpPaper()
	add("lookup", p.Lookup(d.Head(), d.TheLookup(), 0))
	add("lookup-later", p.Lookup(d.Head(), d.TheLookup(), later))
	d.ChooseCountry()
	add("lookup-choose", p.Countries(d.Head(), d.TheCountries()))
	d.LookUpPaper()
	d.InCountry(germany)
	add("lookup-country", p.Lookup(d.Head(), d.TheLookup(), 0))
	for _, of := range []struct{ name, id string }{{"lookup-maker", "whatman"}, {"lookup-facts", "frenckell-paper-mill"}} {
		d.LookUpPaper()
		d.SeeMaker(of.id)
		add(of.name, p.Looked(d.Head(), d.TheLooked(), ""))
	}
}

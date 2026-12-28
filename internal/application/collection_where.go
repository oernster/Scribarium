package application

import (
	"fmt"
	"image"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/geography"
)

const whereTitle = "Where they were made"

// The two maps of the page: the world; under or beside it, larger, the part where many of the countries are small.
var (
	worldExtent = geography.Extent{West: -170, South: -52, East: 178, North: 78, Squeeze: 1}
	nearExtent  = geography.Extent{West: -13, South: 20, East: 64, North: 60, Squeeze: 0.766}
)

// whereTopic is the desk as the page of where the objects were made uses it (FR-102).
type whereTopic struct{ collectionTopic }

func (t whereTopic) Heading() string { return whereTitle }

func (t whereTopic) Credits() string {
	return "Places: the museums' own records. Outlines: Natural Earth, public domain."
}

func (t whereTopic) Called() string {
	at := t.at()
	if at.Land == "" && !at.OffMap {
		return whereTitle
	}
	return "Objects: " + t.made().In(at.Land)
}

// made are the objects as that page has them.
func (d *Desk) made() atlas.MadeOn {
	of := atlas.MadeOn{
		Outlines: d.Outlines, World: worldExtent, Near: nearExtent,
		Words: "The number on a country counts the objects of this collection made there: %d of %d. It does not count all that a country made. An old find counts where its record says it is from. Countries are as they are today.",
	}
	for _, o := range d.Collection.Objects.All() {
		of.Things = append(of.Things, atlas.MadeThing{Name: shortName(&o, nameLetters), Date: or(o.Date, "date "+NotKnown), Notice: o.Notice, Country: o.Country, Record: or(o.Place, o.Culture)})
	}
	return of
}

// madeAt is where the reader is on it.
func (d *Desk) madeAt() atlas.MadeAt {
	at := d.page.Collection
	return atlas.MadeAt{Land: at.Land, OffMap: at.OffMap, Last: d.Collection.Objects.Place(at.Object)}
}

// mendWhere takes a country that nothing here was made in for none.
func (d *Desk) mendWhere(at *CollectionAt) {
	mended := d.made().Mended(atlas.MadeAt{Land: at.Land, OffMap: at.OffMap})
	at.Land, at.OffMap = mended.Land, mended.OffMap
}

// TheWhere is that page.
func (d *Desk) TheWhere(rooms atlas.MadeRooms) atlas.MadePage {
	return d.made().Page(d.madeAt(), rooms)
}

// SeeWhere shows the maps with the list of the countries beside them, else with that of the
// objects on neither.
func (d *Desk) SeeWhere(offMap bool) { d.where("", offMap) }

// SeeLandAt shows what was made in the country in place i of the list.
func (d *Desk) SeeLandAt(i int) { d.where(d.made().Lands()[i].Code, false) }

// TapWhere shows what was made in the country at a pixel of a map; none is there where nothing
// here was made.
func (d *Desk) TapWhere(at image.Point, on atlas.MadeMap) {
	if code := on.Chart.Tapped(at); code != "" {
		d.where(code, false)
	}
}

// SeeMadeAt shows the object in place i of them all from the list beside the maps, to which it
// leads back.
func (d *Desk) SeeMadeAt(i int) {
	at := &d.page.Collection
	at.Among = Among{Listing: MadeIn, ID: at.Land}
	d.SeeObjectAt(i)
}

func (d *Desk) where(land string, offMap bool) {
	at := &d.page.Collection
	d.page.Subject, at.View, at.Land, at.OffMap = Collection, WhereMade, land, offMap
}

// landEntries are the countries as Find has them (FR-014).
func (d *Desk) landEntries() []atlas.Findable[Page] {
	return atlas.MadeFound(d.made(), func(code string) Page {
		return Page{Subject: Collection, Collection: CollectionAt{View: WhereMade, Land: code}}
	})
}

// whereBehind says where the countries are from.
func (d *Desk) whereBehind() string {
	return fmt.Sprintf("An object has a country only where its museum's record names one place it was made in or is from without a doubt; where a record has no place, the culture it names counts if that is a country's name: %d of the %d. The others stand in the list Not on the map, with what is recorded.", d.made().OnMaps(), len(d.Collection.Objects.All()))
}

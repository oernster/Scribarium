package application

import (
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/countries"
)

// Behind names every source of the subject and says what the records leave out (FR-004).
func (t collectionTopic) Behind() (heading string, words []string) {
	of := t.Desk.Collection
	var ofKinds, ofObjects []cited.Words
	for _, k := range of.Kinds.All() {
		ofKinds = append(ofKinds, k.Words...)
	}
	undated, kindless, strays, nowhere, pictured := 0, 0, 0, 0, 0
	var museums, licences []string
	for _, o := range of.Objects.All() {
		if !o.Dated {
			undated++
		}
		if o.Kind == "" {
			kindless++
		}
		if o.Family == "" {
			strays++
		}
		if o.Museum == "" {
			nowhere++
		}
		if o.Words != nil {
			ofObjects = append(ofObjects, *o.Words)
		}
		if o.Picture == nil {
			continue
		}
		if pictured++; !slices.Contains(licences, o.Picture.Licence) {
			licences = append(licences, o.Picture.Licence)
		}
	}
	for _, m := range t.TheChoices().Of[ByMuseum] {
		museums = append(museums, m.Name)
	}
	words = append([]string{
		fmt.Sprintf("The %d families go by how the mark is made. They, the parts of the world and the kind each object is put under were set for this app from what the sources say. The %d kinds of instrument stand each in one family. How a kind marks, its ink and what it is written on are told in a few words of this app.", len(of.Families.All()), len(of.Kinds.All())),
	}, credits.Sources(ofKinds)...)
	return Collection.String(), append(words,
		fmt.Sprintf("The name, maker, date, place, materials and size of each of the %d objects are as the record of its museum has them. What a record leaves out is said to be not known. The museums: %s. For %d the museum is not known.", len(of.Objects.All()), strings.Join(museums, "; "), nowhere),
		fmt.Sprintf("Objects stand by the first year their date gives; one dated by a century stands within the part it names. %d have no date in their record and stand last. The records of %d do not tell which kind they are; %d of those are in no family.", undated, kindless, strays),
		"The words told of an object are whole sentences of its museum or of whoever published its photograph: "+credits.Line(ofObjects)+".",
		fmt.Sprintf("Photographs are held of %d of the objects. Each is credited on its object's page. Their licences: %s.", pictured, strings.Join(licences, ", ")),
		t.whereBehind(), countries.Told,
		"Everything here was read on "+ReadOn+".",
	)
}

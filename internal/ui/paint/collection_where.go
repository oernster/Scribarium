package paint

import (
	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
)

// Where draws where the objects were made: the maps with a list beside them (FR-102).
func (p *Painter) Where(h worded.Head, of worded.MadePage, page int) atlas.Drawn {
	s := p.head(h)
	s.Made(of, p.g.Collection.Where, atlas.MadeActs{Map: CollectionMap, Land: CollectionLand, Thing: CollectionMade, List: ToWhere}, page)
	return s.Finish(h)
}

package layout

import "image"

func (g *Geometry) surfaces() {
	const wide, high, tall, down, least = 480, 968, 510, 1010, 420
	g.Surfaces = g.matter(image.Pt(wide, high), image.Pt(tall, down), least)
}

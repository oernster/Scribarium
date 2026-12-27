package laboratory

import "math"

// SquareMetres is an area.
type SquareMetres float64

// Point is a round, flat and dry one that is pressed on paper and drawn along it (FR-097).
type Point struct {
	Force    Newtons
	Wide     Metres // across, not from the middle
	Friction float64
}

// Area is that of the point: πd² / 4.
func (p Point) Area() SquareMetres {
	const four = 4 // of the formula
	return SquareMetres(math.Pi * float64(p.Wide) * float64(p.Wide) / four)
}

// Pressure is the force by the area.
func (p Point) Pressure() Pascals { return Pascals(float64(p.Force) / float64(p.Area())) }

// Drag is what holds the point back as it is drawn along, the same at any width.
func (p Point) Drag() Newtons { return Newtons(p.Friction * float64(p.Force)) }

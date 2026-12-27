package laboratory

// The dials of the two experiments with paper. The name of each has the step it counts in; the
// tension's is that of the tube.
var (
	PoreTenths       = Dial{1, 10, 200, 1e7}  // of a micrometre
	SoakDegrees      = Dial{0, 0, 120, 1}     // stays in degrees, as Pore has it
	SoakThickTenths  = Dial{5, 10, 1000, 1e4} // of a millipascal second
	PushTenths       = Dial{0, 10, 50, 10}    // of a newton
	PointHundredths  = Dial{10, 50, 200, 1e5} // of a millimetre
	FrictionHundreds = Dial{0, 20, 150, 100}
)

// SoakingSet and PressingSet are the settings of the two, each in the steps of its dial.
type (
	SoakingSet  struct{ Radius, Tension, Angle, Viscosity int }
	PressingSet struct{ Force, Wide, Friction int }
)

// The settings of the first start.
var (
	FirstSoaking  = SoakingSet{PoreTenths.First, TensionHundreds.First, SoakDegrees.First, SoakThickTenths.First}
	FirstPressing = PressingSet{PushTenths.First, PointHundredths.First, FrictionHundreds.First}
)

// Holds says that every setting is within its limits.
func (s SoakingSet) Holds() bool {
	return PoreTenths.Has(s.Radius) && TensionHundreds.Has(s.Tension) && SoakDegrees.Has(s.Angle) && SoakThickTenths.Has(s.Viscosity)
}

func (s PressingSet) Holds() bool {
	return PushTenths.Has(s.Force) && PointHundredths.Has(s.Wide) && FrictionHundreds.Has(s.Friction)
}

// Pore and Point are what the settings describe.
func (s SoakingSet) Pore() Pore {
	return Pore{
		Radius: Metres(PoreTenths.SI(s.Radius)), Tension: NewtonsPerMetre(TensionHundreds.SI(s.Tension)), Angle: Degrees(SoakDegrees.SI(s.Angle)),
		Viscosity: PascalSeconds(SoakThickTenths.SI(s.Viscosity)),
	}
}

func (s PressingSet) Point() Point {
	return Point{Force: Newtons(PushTenths.SI(s.Force)), Wide: Metres(PointHundredths.SI(s.Wide)), Friction: FrictionHundreds.SI(s.Friction)}
}

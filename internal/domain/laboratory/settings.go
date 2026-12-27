package laboratory

// Dial is a quantity the reader sets, in whole steps of its smallest: the least and the most it
// may be, what it is at the first start and how many of the steps make one SI unit.
type Dial struct {
	Least, First, Most int
	Per                float64
}

// To is the nearest setting to v that the dial has: past a limit it is the limit (FR-072).
func (d Dial) To(v int) int { return min(max(v, d.Least), d.Most) }

// Has says that v is within the limits.
func (d Dial) Has(v int) bool { return d.To(v) == v }

// SI is a setting in the unit of the formulas.
func (d Dial) SI(v int) float64 { return float64(v) / d.Per }

// The dials. The name of each has the step it counts in.
var (
	TubeMicrometres = Dial{5, 100, 1000, 1e6}
	TensionHundreds = Dial{2000, 7274, 7600, 1e5}        // of a millinewton per metre
	AngleDegrees    = Dial{0, 0, 180, 1}                 // stays in degrees, as Tube has it
	HeavierTenths   = Dial{7000, 9982, 13000, 10}        // of a kilogram per cubic metre
	GravityMillions = Dial{162000, 980665, 2479000, 1e5} // of ten metres per second squared

	ChannelMicrometres = Dial{10, 50, 200, 1e6}
	PressurePascals    = Dial{-5000, 1000, 5000, 1}
	ViscosityTenths    = Dial{5, 20, 10000, 1e4} // of a millipascal second
	ChannelMillimetres = Dial{1, 10, 100, 1e3}

	StiffnessGigapascals = Dial{50, 100, 250, 1e-9}
	ForceHundredths      = Dial{0, 5, 100, 100} // of a newton
	StripMillimetres     = Dial{2, 5, 15, 1e3}
	WideTenths           = Dial{5, 10, 40, 1e4}  // of a millimetre
	ThickHundredths      = Dial{10, 20, 60, 1e5} // of a millimetre
)

// ChannelDensity is what is taken for granted of the liquid in a channel (FR-076).
const ChannelDensity KilogramsPerCubic = 1000

// RiseSet, FlowSet and BendingSet are the settings of the experiments, each in the steps of its
// dial.
type (
	RiseSet    struct{ Radius, Tension, Angle, Heavier, Gravity int }
	FlowSet    struct{ Radius, Length, Pressure, Viscosity int }
	BendingSet struct{ Stiffness, Force, Length, Wide, Thick int }
)

// The settings of the first start, which Reset gives back (FR-071).
var (
	FirstRise    = RiseSet{TubeMicrometres.First, TensionHundreds.First, AngleDegrees.First, HeavierTenths.First, GravityMillions.First}
	FirstFlow    = FlowSet{ChannelMicrometres.First, ChannelMillimetres.First, PressurePascals.First, ViscosityTenths.First}
	FirstBending = BendingSet{StiffnessGigapascals.First, ForceHundredths.First, StripMillimetres.First, WideTenths.First, ThickHundredths.First}
)

// Holds says that every setting is within its limits. A set with nothing in it does not hold.
func (s RiseSet) Holds() bool {
	return TubeMicrometres.Has(s.Radius) && TensionHundreds.Has(s.Tension) && AngleDegrees.Has(s.Angle) && HeavierTenths.Has(s.Heavier) && GravityMillions.Has(s.Gravity)
}

func (s FlowSet) Holds() bool {
	return ChannelMicrometres.Has(s.Radius) && ChannelMillimetres.Has(s.Length) && PressurePascals.Has(s.Pressure) && ViscosityTenths.Has(s.Viscosity)
}

func (s BendingSet) Holds() bool {
	return StiffnessGigapascals.Has(s.Stiffness) && ForceHundredths.Has(s.Force) && StripMillimetres.Has(s.Length) && WideTenths.Has(s.Wide) && ThickHundredths.Has(s.Thick)
}

// Tube, Channel and Strip are what the settings describe.
func (s RiseSet) Tube() Tube {
	return Tube{
		Radius: Metres(TubeMicrometres.SI(s.Radius)), Tension: NewtonsPerMetre(TensionHundreds.SI(s.Tension)), Angle: Degrees(AngleDegrees.SI(s.Angle)),
		Heavier: KilogramsPerCubic(HeavierTenths.SI(s.Heavier)), Gravity: MetresPerSecondSquare(GravityMillions.SI(s.Gravity)),
	}
}

func (s FlowSet) Channel() Channel {
	return Channel{
		Radius: Metres(ChannelMicrometres.SI(s.Radius)), Length: Metres(ChannelMillimetres.SI(s.Length)), Pressure: Pascals(PressurePascals.SI(s.Pressure)),
		Viscosity: PascalSeconds(ViscosityTenths.SI(s.Viscosity)), Density: ChannelDensity,
	}
}

func (s BendingSet) Strip() Strip {
	return Strip{
		Stiffness: Pascals(StiffnessGigapascals.SI(s.Stiffness)), Force: Newtons(ForceHundredths.SI(s.Force)), Length: Metres(StripMillimetres.SI(s.Length)),
		Wide: Metres(WideTenths.SI(s.Wide)), Thick: Metres(ThickHundredths.SI(s.Thick)),
	}
}

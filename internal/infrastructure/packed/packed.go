// Package packed holds the data built into the app. The files in data are the lists kept by
// hand; cmd/packscribarium holds each to the published sources and makes the photographs
// (REQUIREMENTS.md 6).
package packed

import (
	"embed"
	"errors"
	"image"
	"io/fs"
	"path"
	"slices"

	"remarkablepro-common/domain/countries"
	outlines "remarkablepro-common/infrastructure/countries"
	"remarkablepro-common/infrastructure/packing"
	"remarkablepro-common/infrastructure/photographs"

	"scribarium/internal/domain/collection"
	"scribarium/internal/domain/makers"
	"scribarium/internal/domain/matter"
	"scribarium/internal/domain/mechanisms"
	"scribarium/internal/domain/moments"
	"scribarium/internal/domain/science"
)

// The files, then the folders of the drawings and the photographs, where each is kept by the ID of
// what it is of.
const (
	FamiliesFile   = "families.json"
	KindsFile      = "kinds.json"
	ObjectsFile    = "objects.json"
	MechanismsFile = "mechanisms.json"
	// StillsFile lists the mechanisms drawn once. Without its line there one of them is left out
	// of the app, with whatever leads to it (FR-033).
	StillsFile  = "stills.json"
	MomentsFile = "moments.json"
	MakersFile  = "makers.json"
	// MoreFile lists those that the lookup alone has.
	MoreFile       = "makers-more.json"
	InksFile       = "inks.json"
	SurfacesFile   = "surfaces.json"
	PrinciplesFile = "principles.json"
	ValuesFile     = "values.json"
	Geometry       = "geometry"
	Photographs    = "photographs"

	under  = "data"
	ending = ".json"
)

// Lists are the files of which each holds one list.
var Lists = []string{FamiliesFile, KindsFile, ObjectsFile, MechanismsFile, StillsFile, MomentsFile, MakersFile, MoreFile, InksFile, SurfacesFile, PrinciplesFile, ValuesFile}

//go:embed data
var files embed.FS

// ErrData is data that is not that of this app.
var ErrData = errors.New("not the data of Scribarium")

// Experiments are the IDs of those of the laboratory, in the order they are listed.
var Experiments = []string{"rise", "flow", "bending"}

// All is everything built in but the photographs.
type All struct {
	Collection *collection.List
	Mechanisms *mechanisms.List
	Moments    *moments.Line
	Makers     *makers.List
	Lookup     *makers.Lookup
	Inks       *matter.Inks
	Surfaces   *matter.Surfaces
	Science    *science.List
	Outlines   *countries.Outlines
}

// lists are what the files hold.
type lists struct {
	families   []collection.Family
	kinds      []collection.Kind
	objects    []collection.Object
	mechanisms []mechanisms.Mechanism
	stills     []mechanisms.Still
	moments    []moments.Moment
	makers     []makers.Maker
	more       []makers.Maker
	inks       []matter.Ink
	surfaces   []matter.Surface
	principles []science.Principle
	values     []science.Value
	drawings   map[string]*mechanisms.Drawing
}

// Load reads what is built in. A failure is a build defect, since the files are part of the
// binary.
func Load() (All, error) {
	in, err := fs.Sub(files, under)
	if err != nil {
		return All{}, err
	}
	return Read(in)
}

// Read reads the data in a folder. Whatever names another thing has to name one that is there.
func Read(in fs.FS) (All, error) {
	l := lists{drawings: map[string]*mechanisms.Drawing{}}
	var wrong error
	for i, into := range []any{&l.families, &l.kinds, &l.objects, &l.mechanisms, &l.stills, &l.moments, &l.makers, &l.more, &l.inks, &l.surfaces, &l.principles, &l.values} {
		wrong = errors.Join(wrong, packing.List(in, Lists[i], into, ErrData))
	}
	for _, m := range l.mechanisms {
		if len(m.Drawn) > 0 {
			l.drawings[m.ID] = &mechanisms.Drawing{}
			wrong = errors.Join(wrong, packing.List(in, path.Join(Geometry, m.ID+ending), l.drawings[m.ID], ErrData))
		}
	}
	if wrong != nil {
		return All{}, wrong
	}
	lands, err := outlines.Load()
	if err != nil {
		return All{}, err
	}
	if err := l.check(lands); err != nil {
		return All{}, err
	}
	l.leaveOut()
	return All{
		Collection: collection.New(l.families, l.kinds, l.objects), Mechanisms: mechanisms.New(l.mechanisms, l.drawings), Moments: moments.New(l.moments),
		Makers: makers.New(l.makers), Lookup: makers.NewLookup(slices.Concat(l.makers, l.more)), Inks: matter.NewInks(l.inks), Surfaces: matter.NewSurfaces(l.surfaces), Science: science.New(l.principles, l.values), Outlines: lands,
	}, nil
}

// Before a photograph's key comes what it is of; an object's is its ID alone.
const (
	OfAnInk      = "ink-"
	OfASurface   = "surface-"
	OfAPerson    = "portrait-"
	OfAMoment    = "moment-"
	OfAMakersOwn = "thing-" // what a maker made
	OfAKind      = "kind-"  // one of which no object is held
)

// Picture is a photograph by its key, whole for its page or small for a list.
func Picture(key string, small bool) (image.Image, error) {
	in, err := fs.Sub(files, path.Join(under, Photographs))
	if err != nil {
		return nil, err
	}
	return photographs.Read(in, key, small)
}

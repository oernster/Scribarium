// Command screenshot draws the app's screens on a computer, for the pictures
// in the README and on the project site:
//
//	go run ./cmd/screenshot -out docs
//
// The folder must exist.
package main

import (
	"fmt"
	"log"

	"remarkablepro-common/infrastructure/pngfile"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/screens"

	"scribarium"
	"scribarium/internal/application"
	"scribarium/internal/infrastructure/packed"
	"scribarium/internal/ui/shot"
)

func main() { pngfile.Command(draw) }

// draw draws every screen over what is built in.
func draw() ([]shots.Shot, error) {
	about, err := screens.NewAbout(scribarium.Manifest, scribarium.Logo)
	if err != nil {
		return nil, fmt.Errorf("about: %w", err)
	}
	all, err := packed.Load()
	if err != nil {
		return nil, err
	}
	return shot.Draw(application.Sources(all), shot.Sample(), about, atlas.Pictures{Read: packed.Picture, Log: log.Default()}, log.Default())
}

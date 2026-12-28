package main

import (
	"context"

	shared "remarkablepro-common/infrastructure/sources"
	"remarkablepro-common/ui/canvas"

	"scribarium/internal/infrastructure/packed"
	"scribarium/internal/infrastructure/sources"
)

// articles holds every sentence of Wikipedia to its article's revision (FR-011).
func (p packer) articles(ctx context.Context) (string, error) {
	of, _ := sources.Passages(p.all)
	return p.Articles(ctx, of)
}

// reading leaves out the site whose pages, those of the Smithsonian's museums, answer no program.
var reading = shared.Reading{Refuse: []string{"n2t.net"}}

// pages holds every sentence of any other page to it (FR-011).
func (p packer) pages(ctx context.Context) (string, error) {
	_, of := sources.Passages(p.all)
	return p.Pages(ctx, of, reading)
}

// photographs makes the two pictures of each thing that has one and takes away those of nothing
// (FR-020, FR-052, FR-062).
func (p packer) photographs(ctx context.Context) (string, error) {
	return p.Photographs(ctx, canvas.Whole, packed.Photographs, shared.Shots(sources.Shots(p.all)))
}

// writeCredits writes who made what (FR-004).
func (p packer) writeCredits(context.Context) (string, error) {
	return p.WriteCredits(sources.Credits(p.all))
}

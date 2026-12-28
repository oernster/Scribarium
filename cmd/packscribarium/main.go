// Command packscribarium holds the data built into the app to its published sources
// (REQUIREMENTS.md 4.1) and makes the photographs. The lists it reads are the ones built in,
// kept by hand in internal/infrastructure/packed/data: it changes none of them and says what
// is wrong. Every answer is kept in build/sources, so a second run asks for nothing:
//
//	go run ./cmd/packscribarium
//	go run ./cmd/packscribarium -only photographs
//	go run ./cmd/packscribarium -kept
package main

import (
	shared "remarkablepro-common/infrastructure/sources"

	"scribarium/internal/infrastructure/packed"
)

// agent is how the command names itself to the sites it asks.
const agent = "Scribarium-research/0.1 (https://paperdev.ink/)"

// packer is what the parts work with.
type packer struct {
	shared.Holding
	all packed.All
}

// parts are what can be done alone, in the order it is done.
func (p packer) parts() []shared.Part {
	return []shared.Part{{Name: "articles", Do: p.articles}, {Name: "pages", Do: p.pages}, {Name: "photographs", Do: p.photographs}, {Name: "credits", Do: p.writeCredits}}
}

func main() {
	shared.Command(agent, func(by shared.Holding) ([]shared.Part, error) {
		all, err := packed.Load()
		return packer{Holding: by, all: all}.parts(), err
	})
}

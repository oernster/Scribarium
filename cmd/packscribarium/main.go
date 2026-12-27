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
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"

	"remarkablepro-common/infrastructure/pace"
	"remarkablepro-common/infrastructure/picture"
	shared "remarkablepro-common/infrastructure/sources"
	"remarkablepro-common/infrastructure/wikipedia"

	"scribarium/internal/infrastructure/packed"
)

const (
	target = "internal/infrastructure/packed/data"
	kept   = "build/sources"
	// patience is how long everything may take.
	patience = 2 * time.Hour
	// agent is how the command names itself to the sites it asks.
	agent = "Scribarium-research/0.1 (https://paperdev.ink/)"
)

// rules are the pace each site is asked at.
var rules = pace.Rules{Gap: 1500 * time.Millisecond, Limit: time.Minute, Patience: 5 * time.Minute, Rest: time.Minute}

// originals are the limits of what is fetched.
var originals = picture.Limits{Bytes: 48 << 20, Side: 10240}

// packer is what the parts work with.
type packer struct {
	all  packed.All
	wiki shared.Pages
	from shared.Bytes
	// folder is where the photographs go, credits the file that names their makers.
	folder, credits string
}

// parts are what can be done alone, in the order it is done.
func (p packer) parts() []shared.Part {
	return []shared.Part{{Name: "articles", Do: p.articles}, {Name: "pages", Do: p.pages}, {Name: "photographs", Do: p.photographs}, {Name: "credits", Do: p.writeCredits}}
}

// run does the part called only, every one where that is empty.
func (p packer) run(ctx context.Context, only string) error {
	return shared.Run(ctx, p.parts(), only, func(told string) { fmt.Println(told) })
}

func main() {
	only := flag.String("only", "", "do one part alone")
	still := flag.Bool("kept", false, "ask no site: a source that is not in "+kept+" is a failure")
	flag.Parse()
	ctx, stop := context.WithTimeout(context.Background(), patience)
	defer stop()
	if err := pack(ctx, *only, *still); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func pack(ctx context.Context, only string, still bool) error {
	all, err := packed.Load()
	if err != nil {
		return err
	}
	ask := shared.Clients{Folder: kept, Still: still, Paced: pace.New(http.DefaultTransport, rules, pace.SystemClock{}, agent)}
	return packer{
		all: all, wiki: shared.Wiki{Client: ask.For(wikipedia.Kind), API: wikipedia.API},
		from: shared.Asked{Client: ask.For(""), Most: originals.Bytes}, folder: target, credits: "SOURCES.md",
	}.run(ctx, only)
}

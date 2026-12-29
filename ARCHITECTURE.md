# Architecture

The requirements live in [REQUIREMENTS.md](REQUIREMENTS.md). The approved screens
are the golden images in `cmd/screenshot/testdata`, one for each layout. What was chosen and what it
costs is told in plain words in [DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md).

## 1. Invariants

| # | Invariant | Enforced by |
|---|---|---|
| I-1 | Dependencies point inwards: `ui → application → domain ← infrastructure`, across this module and the shared one alike | `tests/structural/structural_test.go`, which runs the shared guards (`remarkablepro-common/archtest`) |
| I-2 | The domain imports no I/O, concurrency or randomness package and never reads the wall clock | the same guard |
| I-3 | One home for colours, `internal/ui/theme`; pure hues, black, white and greys only | the same guard; `internal/ui/theme/theme_test.go` |
| I-4 | No user-specific data in source, tests or docs | the same guard |
| I-5 | No Go file over 400 lines; none in the 381 to 399 band | the same guard |
| I-6 | Every screen draws exactly as its golden image; no word is cut | `cmd/screenshot/main_test.go`, `tests/fit` |
| I-7 | Nothing is fetched until the reader asks for an article | the shared `ui/atlas/loop` tests |
| I-8 | A panic while drawing or beside the loop is a line in the log and a screen that says so; the app goes on | the same tests |
| I-9 | Ink that cannot be saved stays on the page and is said to be unsaved | the shared `ui/writing` tests (`TestInkThatCannotBeSaved`) |
| I-10 | A sentence stands unchanged with its source beside it | `TestTheWordsAreClean` in `internal/infrastructure/sources`; `cmd/packscribarium` against the sources themselves |
| I-11 | What is no original says so; a kind, a family or a maker with nothing held says so | `TestTheObjectsAreClean`, `TestWhatIsNotHeldAndWhereSourcesDiffer` and `TestTheMakers` in `internal/infrastructure/packed` |
| I-12 | The laboratory's formulas agree with values worked out apart from the app | the tests of `internal/domain/laboratory` |
| I-13 | A still drawing that nothing published bears out can be left out by its ID alone, with every way to it | the tests of `internal/infrastructure/packed` |
| I-14 | An entry that cannot be saved stays on the screen with what was entered; a damaged file of entries is kept apart, never written over | `TestWhatCannotBeSaved` in `internal/application`; `TestADamagedFileIsSetAside` in `internal/infrastructure/mydesk`; `TestAPenThatCannotBeSaved` in `internal/ui/app` |

## 2. Layers

```
internal/domain/
  collection                the families, the kinds and the objects
  mechanisms                the mechanisms by group; the outline of every part of one at each
                            stage (Drawing); the stills
  moments                   the moments, by part of the world and by sort of event
  makers                    the people, the firms and the legend, with their patents
  matter                    the inks and the surfaces
  science                   the principles by group, the measured values, the pencil leads
  laboratory                capillary rise, flow in a channel, bending, ink soaking along paper, the
                            pressure of a point and the light a dye lets through as formulas, with the
                            limits of each setting; paper that aged under ink, as measured
  trace                     what the pen's own readings come to: length, time, speed, pressure
  desk                      the reader's own pens, inks, papers and sessions: what an entry may hold,
                            what stays of one that is deleted
internal/application        what the app does: Desk (the page of each subject and every word
                            it shows) over the shared desk; files for each subject
internal/infrastructure/
  packed                    the data and photographs built in and the reading of them
  sources                   what is quoted of each source and the credits
  mydesk                    the files of the reader's own entries, a notebook for each sample, the
                            trace kept
internal/ui/
  theme                     what each pure hue is used for, beside the shared hues
  layout                    where everything sits in each layout
  paint                     the app's own pages, on the shared painter
  app                       those pages in the shared run loop: what each tap does
  shot                      one of each screen in both layouts
cmd/scribarium              the composition root
cmd/packscribarium          holds the data to its published sources; makes the photographs
cmd/genicon                 the launcher icon, from assets/app-icon.png
cmd/screenshot              writes the screens as pictures; holds the golden images
files.go                    the files built in from the repository's root
appload/                    the AppLoad manifest
testkit/                    what the tests share
tests/fit                   every page in both layouts: nothing cut, every letter drawn
tests/structural            the shared guards over this tree
tests/speed                 the pages timed, run on the tablet
```

## 3. How it runs

### 3.1 From the sources to the tablet

The lists are kept by hand in `packed/data`. `cmd/packscribarium` holds every sentence in them to
its source, at the version recorded beside it; it makes the photographs and SOURCES.md. The app
reads what is built in once, at its start; `packed.Load` refuses data that points at something
Scribarium does not hold.

### 3.2 A subject

Each of the eight has files of its own name in `application`, `ui/layout` and `ui/paint`: `collection`,
`mechanisms`, `timeline`, `makers`, `inks`, `surfaces`, `science` and `laboratory`. In the domain the
timeline is `moments`; the inks and the surfaces are both in `matter`. What joins them is
`application/desk.go`, `application/page.go`, `application/see.go` (the ways from one subject into
another), `layout/layout.go`, `paint/acts.go`, `paint/front.go` and `app/app.go`.

`mydesk` is what the reader keeps: the pens, inks, papers and sessions (`domain/desk`), the pages
about them (`application/mydesk*.go`) and the files (`infrastructure/mydesk`). The type `Desk` in
`application/desk.go` is the whole app's, not the reader's own. An entry keeps its number for good
and no number is given twice, so a session still names the right pen after another is deleted.

The trace of a pen (`domain/trace`, `application/trace.go`) is measured from the marker's own device,
which the shared `infrastructure/marker` reads. The box it is written in is one of the shared
`ui/writing` that measures; it is read on that page alone. The strokes are dropped as the page is left
unless the reader keeps them.

Where the objects were made (`collection_where.go` in `application` and `paint`) is the shared page of
that kind; the app gives it the objects, the part of the world its near map shows and the words.

The makers are in two lists: `makers.json` has the 40 with a full page, in the order they lived;
`makers-more.json` those who are only looked up. `makers.Lookup` holds both, filed by craft, country and
name (`lookup.go` in `domain/makers`, `application`, `layout` and `paint`). A maker of the first
list opens the same page from either.

### 3.3 A mechanism in stages

`packed/data/geometry` holds each part of a mechanism as outlines, already moved to where it is at
every stage, with the pairs that are made to pass into one another. Nothing is worked out on the
tablet. A mechanism with no such file is a still drawing; `stills.json` lists those with the
published figure or description each was compared with. One that is in neither is left out as the data are read,
with every way that leads to it, so nothing else has to be changed.

### 3.4 The loop

One goroutine, the shared `ui/atlas/loop`, owns the desk and the screen. A page records the
places on it that answer a tap as it draws them, so what is drawn and what answers cannot
differ. A subject's acts are numbered in a block of its own (`paint/acts.go`), by which a
tap finds its way to the subject.

### 3.5 What is kept

| File | Holds |
|---|---|
| `~/.config/scribarium/state.json` | the bookmarks, the order of the notes, the pens as they were last left |
| `~/.config/scribarium/notes/` | one file for each thing written about |
| `~/.config/scribarium/desk.json` | the reader's pens, inks and papers |
| `~/.config/scribarium/sessions.json` | the writing sessions |
| `~/.config/scribarium/sessions/` | the sample of each session, one file each |
| `~/.config/scribarium/trace.json` | the trace of a pen the reader kept, one at a time |
| `~/.cache/scribarium/articles/` | one file an article, with an index |
| `~/.cache/scribarium/pictures/` | each picture as fetched |

Every file is written whole or not at all. Nothing is ever removed to save space. Notes and
entries that cannot be read are moved aside and kept.

## 4. What comes from the shared module

| Shared piece | Used for |
|---|---|
| `domain/cited`, `application/credits` | the words and pictures of others with who made them |
| `domain/dates`, `infrastructure/clock` | the day and which object has its turn on it |
| `infrastructure/sources`, `photographs`, `answers`, `pace` | holding the data to its sources and making the photographs |
| `application/atlas`, `ui/atlas`, `ui/atlas/loop`, `ui/atlas/shots` | all that every such app has: bookmarks, notes, moves, the head and foot of a page, the lists, the line of time, the choices, the search, the run loop |
| `ui/reader`, `infrastructure/shelf` | fetching, keeping and showing a Wikipedia article |
| `infrastructure/launch`, `statefile`, `notebooks`, `awake`, `genicon`, `pngfile` | the start, the files kept, staying awake while fetching, the launcher icon, the pictures of the screens |
| `domain/surface`, `infrastructure/qtfb` | the screen: turns, taps, the pen and parts shown again |
| `infrastructure/marker`, `ui/writing` | the marker's own readings; boxes to write in, one that measures |
| `infrastructure/countries`, `application/atlas`, `ui/atlas` | the outlines of the countries; the page of where things were made |
| `ui/canvas`, `ui/theme`, `ui/screens` | drawing, the pure hues, the menu, About and the licence |
| `testkit`, `testkit/atlaskit`, `archtest` | golden images, the fake screen, an app under test, the guards |
| `gate.ps1`, `build-app.ps1`, `deploy-app.ps1` and their `.sh` twins | what the scripts here run |

## 5. Design decisions

| Decision | Chosen | Rejected | Why |
|---|---|---|---|
| The frame of the app | the shared one | a copy of it | one fix reaches every app |
| The page kept in a bookmark | a struct with a part for each subject | a page type for each | a bookmark is plain JSON; a subject adds fields to its own part alone |
| How a mechanism moves | stages, one tap apart | animation | the panel cannot show one |
| Its shapes | outlines made beforehand | outlines worked out on the tablet | each stage was tested part against part before it was built in |
| A still drawing nobody has borne out | left out by one deleted line | shown with a warning | a wrong drawing teaches whatever is written under it |
| The counts on the front page | counted from the data | written down | a mechanism left out would make them wrong |
| A maker without a usable portrait | words that say so | a likeness of doubtful standing | a picture of somebody else is a wrong statement |
| The makers to look up | a list of their own, beside the first | one long list by date | 427 in the order they lived is no way to find one |
| What a firm sells today | sentences on it left out | the article's opening whole | it reads as an advertisement and goes out of date |
| A patent's days | filed and granted apart | one date | neither is the day of the invention |
| A deleted pen that sessions name | its name stays in them | the sessions go with it | what was written with it is the reader's own |
| A session's sample | a page of the shared notebook with its tools above it | a small box | it is written with the pen, as notes are |
| Pressure in a trace | the marker's own count, 0 to 4,096 | newtons | nothing published says what force a count stands for |
| An object found, not made, in a country | counted where its record says it is from | left off the map | the page says so; the record knows no more |
| The laboratory's starting values | set as the desk opens | zeros in a new bookmark | a tube of no width has no answer |

See [TESTING.md](TESTING.md) for the gate and what each suite proves;
[DEVELOPMENT.md](DEVELOPMENT.md) says how to build it.

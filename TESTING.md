# Testing

## Before the first run

On Windows, allow Go's build folder in the anti-virus: a quarantined test
binary reports "ok" having run nothing. `go env GOCACHE` and
`go env GOTMPDIR` name the folders (an empty `GOTMPDIR` means the system
temporary folder).

The code shared with the other apps is tested in its own repository,
`reMarkablePro-common`, with its own gate. Run every app's gate after changing
it.

## The gate

```powershell
.\test.ps1
```

On macOS and Linux, `./test.sh` runs the same gate through `gate.sh`.

`test.ps1` runs the shared module's `gate.ps1` over this tree. The formatting is checked
first and stops it; the rest run at the same time, each told in this order. Any
failure fails the gate:

1. `gofmt -l` over `cmd`, `internal`, `testkit` and `tests`: nothing may be
   listed.
2. `go vet ./...` on this machine.
3. `go vet ./...` for `linux/arm64`, the tablet.
4. `staticcheck` (fetched through `go run` on first use).
5. `go test ./...`: every suite.
6. Coverage of the domain and application layers, failing below the floor or where a statement
   was run by no test; it names each.

Read the exit code, never the text: `$LASTEXITCODE` is 0 when every step
passed.

### The coverage floors

| Layer | Floor | Why |
|---|---|---|
| `internal/domain`, `internal/application` | 100% | reachable with no network, no device and no clock |
| `internal/infrastructure` | none | its tests read all that is built in; the disk's own faults are the shared module's |
| `internal/ui` | none | the drawing is proved by the golden images and `tests/fit`, which other packages hold |

## What each suite proves

`internal/domain`: the laboratory's results agree with reference values worked out apart from the
app in 60 digits; a setting stays within its limits; a family, a kind and a maker find their
objects; a moment and a life stand where their dates put them; an entry holds only what could have
been entered; the length, time and speed of a trace are those worked out by hand.

`internal/application`: every page's words for every subject; the object of the day, each of them
once before any comes again; what every page leads to; bookmarks from an older or a damaged file; a pen, an ink, a paper and a
session entered, changed, deleted and refused where they cannot be written; a trace measured, kept and
dropped; every object counted under its country or listed as on no map; every maker looked up by craft,
country and name, with the way back to the list.

`internal/infrastructure`: what is built in reads back whole, holds no scraps of its sources'
markup and points at nothing Scribarium has not; damaged data is refused; a still that is left out
takes every way to it along. The reader's entries are there after a restart; a damaged file of them
is set aside.

`internal/ui/layout`: what stands on a page stands apart from the rest of it.

`internal/ui/theme`: every colour is a pure hue, black, white or a grey.

`internal/ui/app` runs the real loop on a fake screen that taps, drags, writes, turns and
closes: every way from one page to another. A made-up marker gives the readings of a trace; nothing of
one is left once its page is. What the loop does for every such app is tested in
reMarkablePro-common.

`tests/fit` draws every page in both layouts, the front page with the object of every day: nothing
may be cut or lie on anything else, the font must hold every letter and every button must be large
enough for a finger.

`cmd/screenshot` compares the screens in both layouts with their golden images. Plain
shapes stand in for the photographs.

`cmd/packscribarium` plants a fault in each part of a small list and looks for the command to name
it; it holds the fonts to every letter of the words built in.

`tests/structural` runs the shared guards over this tree. The guards' own tests
plant a violation for each.

## What the tests never do

They never reach the network, the tablet or the clock. Articles and pictures in them
are made up.

How the colours and the text read on the panel is checked by hand on a real tablet.

## Golden images

A deliberate change to a screen is drawn again with `-update`, then each image
in `cmd/screenshot/testdata` is looked at before it is kept.

```powershell
go test ./cmd/screenshot/ -update
```

## Timing the pages on the tablet

`tests/speed` times each kind of page. It holds no checks, so read the times against the 2 seconds of NFR-SPEED-001. Close every other app first.
The tablet slows its processor to save power, so one page can take nearly three times as
long from one draw to the next: run it several times and read the slowest.

```powershell
$env:GOOS = 'linux'; $env:GOARCH = 'arm64'; $env:CGO_ENABLED = '0'; go test -c -o build/speed.test ./tests/speed; Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED
```

```powershell
scp build/speed.test root@<tablet address>:/home/root/speed.test
```

```powershell
ssh root@<tablet address> "chmod +x /home/root/speed.test; /home/root/speed.test -test.run=NONE -test.bench=. -test.benchtime=2x; rm /home/root/speed.test"
```

## Running part of the suite

```powershell
go test ./internal/application/...
```

```powershell
go test -run TestTheObjectsAreClean ./internal/infrastructure/packed/
```

See [ARCHITECTURE.md](ARCHITECTURE.md) for the layers and
[DEVELOPMENT.md](DEVELOPMENT.md) for building it.

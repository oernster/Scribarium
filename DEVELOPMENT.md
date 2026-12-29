# Development

How to work on Scribarium from source and put it on the tablet. Every command
is PowerShell, run from the repository root unless it says otherwise. Every
script also has a twin for macOS and Linux: `test.sh`, `build.sh`,
`deploy.sh <tablet address>` and `common.sh --check`.

## Tools

| Tool | For | Where |
|---|---|---|
| Go 1.26 | building and testing | https://go.dev/dl/ |
| Git | getting the source | https://git-scm.com/ |
| OpenSSH client (`ssh`, `scp`) | deploying to the tablet | built into Windows 10 and 11 |

`staticcheck` needs no install: the gate fetches it through `go run` the first
time, so that first run needs the network. Deploying needs the tablet in
developer mode with xovi and AppLoad 0.6.0, reachable over SSH by key; the
shared module's
[SETUP.md](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md)
covers it step by step.

## Getting the source

```powershell
git clone https://github.com/oernster/Scribarium.git
```

```powershell
Set-Location Scribarium
```

It builds against the shared module, which `go.mod` reaches through a `replace`
directive pointing at `../reMarkablePro-common`. `build.ps1`, `test.ps1` and
`deploy.ps1` each run `common.ps1` first, which clones the module there when it
is missing. A copy already there is used as it is; update it yourself:

```powershell
git -C ..\reMarkablePro-common pull
```

## Testing

```powershell
.\test.ps1
```

[TESTING.md](TESTING.md) says what it runs and how to read the result.

## Building

```powershell
.\build.ps1
```

The steps are the shared module's `build-app.ps1`. In order, it:

1. Runs `test.ps1`; a failure stops the build.
2. Reads `VERSION`.
3. Empties `build\scribarium`.
4. Builds `cmd/scribarium` for `linux/arm64` with no C code into
   `build\scribarium\scribarium`.
5. Scales the logo into the launcher icon with `cmd/genicon`.
6. Writes the AppLoad manifest from `appload\external.manifest.json` plus the
   version.
7. Lists the three files.

## Deploying

Close Scribarium first, from its own menu: a running binary cannot be replaced.

```powershell
.\deploy.ps1 -Tablet <tablet address>
```

The computer must be online, even with the tablet on its cable: `deploy.ps1` reads the list of published
versions first and refuses a build later than the published one.

It copies the three files to `/home/root/xovi/exthome/appload/scribarium/` and
never touches what the app keeps. To be sure the tablet runs what you built,
compare the two hashes:

```powershell
(Get-FileHash build\scribarium\scribarium).Hash.ToLower()
```

```powershell
ssh root@<tablet address> "sha256sum /home/root/xovi/exthome/appload/scribarium/scribarium"
```

## Running and the log

There is no way to run it on Windows: the screen exists only inside AppLoad,
which hands it over through the `QTFB_KEY` variable. On the tablet it keeps:

| What | Where |
|---|---|
| Articles and pictures | `/home/root/.cache/scribarium/` |
| The log | `/home/root/.cache/scribarium/scribarium.log` |
| The bookmarks | `/home/root/.config/scribarium/state.json` |
| The notes, one file for each thing written about | `/home/root/.config/scribarium/notes/` |
| The reader's pens, inks and papers | `/home/root/.config/scribarium/desk.json` |
| The writing sessions | `/home/root/.config/scribarium/sessions.json`; the samples in `sessions/` beside it |
| The trace of a pen that was kept | `/home/root/.config/scribarium/trace.json` |

```powershell
ssh root@<tablet address> "tail -n 40 /home/root/.cache/scribarium/scribarium.log"
```

Its screens can be drawn on a computer:

```powershell
go run ./cmd/screenshot -out build
```

## Changing the data

The lists in `internal/infrastructure/packed/data` are kept by hand. A command holds them to
their published sources: every sentence to its article's revision or to its page. The same
command makes the photographs and `SOURCES.md`:

```powershell
go run ./cmd/packscribarium
```

It changes none of the lists; it stops at whatever its source does not hold and says which. Every
answer is kept in `build\sources`, about 120 MB, so a second run asks for nothing twice. The
first asks slowly, as the sites wish. `-kept` asks no site at all: what is not in that folder is
then a failure. One part can be done alone: `articles`, `pages`, `photographs` or `credits`:

```powershell
go run ./cmd/packscribarium -only photographs
```

It counts what is left for an eye to read: some museums' pages answer no program, while the scans
of patents and of the National Bureau of Standards cannot be read as text.

### Leaving a still drawing out

`stills.json` has one line for each mechanism drawn without stages. `Compared` and `Address` name
the published figure or description it was compared with. Delete its line and the mechanism is gone from the app
with every way that leads to it; the front page counts one fewer.

The files of `geometry` hold every part of a mechanism at each stage. No command makes them;
the tests hold them to their rules.

## Removing it

These delete the app, then everything it kept: bookmarks, notes and all of My desk. They cannot
be undone.

```powershell
ssh root@<tablet address> "rm -r /home/root/xovi/exthome/appload/scribarium"
```

```powershell
ssh root@<tablet address> "rm -r /home/root/.config/scribarium /home/root/.cache/scribarium"
```

## When something goes wrong

| What you see | Why | What to do |
|---|---|---|
| "Needs Wi-Fi the first time" | the article is not kept yet and could not be fetched | turn Wi-Fi on, tap "Read about it" again; the log says why |
| "Wikipedia is busy; try again later" | Wikipedia asked the app to wait | try again later; the rest of the app is not affected |
| "Cannot reach <address> over SSH." | the tablet is asleep, off the network or the address changed | wake it, check its address |
| "Copying the app failed" | the binary is in use | close Scribarium, deploy again |
| "The old pages are unreadable; they are kept." | a file of notes is damaged | the old file is in `notes`, its name ending in `.unread` |
| "Not saved yet. Done twice leaves it unsaved." | a file of notes could not be written | the log says why; it is tried again at each change |
| A test passes having run nothing | the anti-virus quarantined the test binary | see the top of [TESTING.md](TESTING.md) |

## Versioning

`VERSION` holds the only version. `files.go` embeds it for About, the log and
the name the app gives when it fetches; the build writes it into the manifest.

## Cutting a release

1. `.\build.ps1` while `VERSION` still holds the published version; read the exit code.
2. Deploy and check the change on the tablet. `deploy.ps1` refuses a version later than the
   published one, so a tablet is never ahead of what is released.
3. Bump `VERSION`. Write the release notes in `NOTES.md` (kept out of git) and add the release
   to the top of `docs/whats-new.html`, with no date.
4. `.\build.ps1` again and read the exit code.
5. Commit, tag and push.
6. Release the tag on GitHub with the app's install package, which InkFoundry's `cmd/package`
   makes from the build.

InkFoundry offers the version once it is on
[the published list](https://paperdev.ink/inkfoundry/catalogue.json), which picks up a release by
itself.

## Standing rules

- A rule the app follows is written in [REQUIREMENTS.md](REQUIREMENTS.md)
  first, with a worked example.
- A piece a second app needs moves to `reMarkablePro-common`; it is never
  copied.
- The domain and application layers stay at 100% coverage.
- A golden image is redrawn only for a deliberate change, then looked at.
- What the source does not have is "not known"; nothing is filled in from its
  neighbours.

See [ARCHITECTURE.md](ARCHITECTURE.md) for the layers and
[TESTING.md](TESTING.md) for the gate.

# Scribarium

![The front page in landscape: the object of the day beside the nine tiles](docs/scribarium-front-landscape.png)

*The app's own screens, drawn by `cmd/screenshot`. Held the other way round, the
tablet shows the [portrait page](docs/scribarium-front-portrait.png).*

The story of writing instruments, from clay to e-paper, for the reMarkable Paper Pro. Its words,
records and photographs are built in, so they need no network.
A full Wikipedia article needs Wi-Fi the first time you open it.

> **Commercial licences available.** Scribarium is free and open source under
> GPL-3.0. If those terms do not suit what you are building, such as a
> closed-source product, a commercial licence can be bought from me separately.
> It covers my own code; third-party libraries, the museums' and
> Wikipedia's words, the photographs keep their own licences. See
> [commercial licensing](https://ernster.dev/commercial-licensing.html).

## Who it is for

Anyone with a reMarkable Paper Pro in developer mode, with xovi and AppLoad, who
wonders how a pen fills, why ink climbs a slit or who first put a ball in a point.

## Who it is not for

- An unmodified tablet.
- Anyone who wants to value, buy or mend a pen.
- Anyone who wants a recipe for ink or advice on repairing a manuscript.
- Anyone who wants handwriting turned into typed text: notes stay as ink.

## What it does

- **Collection:** 158 objects from open museum collections, each with its photograph, beside 81
  kinds of instrument in 13 families. Choose objects by family, part of the world, century or
  museum; put two or three side by side. A model says that it is one.
- **Where they were made:** two maps count the objects of this collection made in each of 21
  countries. A tap on one lists them; those whose records name no single country have a list too.
- **Mechanisms:** 30 of them, from a stylus in clay to a pen sensed by a screen. Nine are drawn
  stage by stage: tap from one to the next and see where the ink goes and where the air does.
- **Timeline:** 118 moments, each with what sort of event it was. A patent filed is told apart
  from one granted.
- **Makers:** 29 people, ten firms and one legend, called one.
- **Look up a maker:** 427 makers of paper, ink, pens, pencils, typewriters and more, from A to Z or by
  country, with the firms founded near then.
- **Inks:** 24, from soot to gel, with what sources measured of them.
- **Surfaces:** 20, from clay to electronic paper.
- **Science:** 35 principles, with a chart of how hard pencil leads are.
- **Laboratory:** a liquid in a narrow tube, flow in a channel, the bending of a strip, ink soaking
  along paper, the pressure and drag of a point and how much light a dye lets through. Set the
  figures and see the answer.
- **Paper that aged under ink:** how much of its strength each of seven papers kept, as measured by
  the National Bureau of Standards.
- **The trace of a pen:** write on the page for it and see how long the line is, how fast you wrote and
  how the pressure rose and fell. Keep one and the next stands beside it.
- **My desk:** your own pens, inks and papers, named by hand or typed, with a note about each. Write
  down a session: which pen, ink and paper, how it flowed, felt and feathered, up to five stars
  and a sample in your own hand. A pen's page lists the sessions with it.
- **Object of the day** on the front page.
- **Find** any of them by name, accents or not.
- **Notes by hand** about any one of them.
- **Read about it** opens the Wikipedia article with its pictures. It needs Wi-Fi
  the first time; after that it is kept on the tablet.
- **Bookmarks** keep a page to come back to.
- **Turns with the tablet** between a landscape and a portrait layout.

Every page says what stands behind it: Sources, Measured, Worked out or Schematic; My desk says
Yours. What no source gives is written "not known". The objects are what open collections hold, so
they do not stand for the whole world. The laboratory is of ideal tubes and strips: it does not tell how a real pen
writes. The ink on the screen is not the colour of the ink it tells of. A sample on My desk is drawn
on the tablet: it does not show what your ink looks like on paper. A trace gives pressure as the
marker's own count, never as a force. The map counts this collection, not all that a country made. The makers to
look up are those Wikipedia or Wikidata tells of, not all there were; no page says what a firm sells now.

It asks for no account and has no active AI in the software. Nothing leaves the tablet but the
requests for an article you ask to read. Each names the app, its version and
this page, as Wikipedia asks.

## Built with

| Part | With |
|---|---|
| Language | Go 1.26, one binary with no C code |
| Screen | AppLoad's qtfb, through [reMarkablePro-common](https://github.com/oernster/reMarkablePro-common) |
| Objects and their photographs | the open collections of [The Metropolitan Museum of Art](https://www.metmuseum.org/art/collection), the [Cleveland Museum of Art](https://www.clevelandart.org/open-access), the [Rijksmuseum](https://www.rijksmuseum.nl/en), the [Smithsonian](https://www.si.edu/openaccess), the [Walters Art Museum](https://art.thewalters.org) and others; [Wikimedia Commons](https://commons.wikimedia.org). [SOURCES.md](SOURCES.md) names each maker |
| Kinds, mechanisms, moments, makers, inks, surfaces and principles | sentences of [Wikipedia](https://en.wikipedia.org), each at a recorded revision; sentences and figures of the National Bureau of Standards; expired patents |
| Facts of the makers to look up | [Wikidata](https://www.wikidata.org), each at a recorded revision |
| Outlines of countries | [Natural Earth](https://www.naturalearthdata.com), through reMarkablePro-common |
| Hardness of pencil leads | [a preprint](https://doi.org/10.21203/rs.3.rs-10448967) that others have not reviewed |
| Articles | Wikipedia's MediaWiki API and Wikimedia Commons |
| Fonts | DejaVu Sans and DejaVu Serif, embedded |

## Install

On Windows, a Mac with Apple Silicon or 64-bit Linux, [InkFoundry](https://ernster.dev/InkFoundry/) does it:

1. Keep your documents first: the apps need developer mode and turning it on
   erases the tablet. [How to back up](https://ernster.dev/Scribarium/backup.html).
2. [Download InkFoundry](https://ernster.dev/InkFoundry/download.html),
   run it and connect the tablet with its cable. It prepares the tablet.
3. Tick Scribarium and press Install.
4. Open AppLoad on the tablet and start Scribarium.

### From source

Prepare the tablet once with the
[setup guide](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md).
Then, with Go 1.26 installed and the computer online:

```powershell
git clone https://github.com/oernster/Scribarium.git
Set-Location Scribarium
.\build.ps1
.\deploy.ps1 -Tablet <tablet address>
```

```sh
git clone https://github.com/oernster/Scribarium.git
cd Scribarium
./build.sh
./deploy.sh <tablet address>
```

After a reMarkable software update, AppLoad has to be
[set up again](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md#after-a-remarkable-software-update).

## Test

```powershell
.\test.ps1
```

```sh
./test.sh
```

## Documents

- [REQUIREMENTS.md](REQUIREMENTS.md): what it does and the test behind each rule
- [ARCHITECTURE.md](ARCHITECTURE.md): the layers and the decisions
- [DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md): what was chosen, what it costs and why
- [TESTING.md](TESTING.md): the gate and what each suite proves
- [DEVELOPMENT.md](DEVELOPMENT.md): working on it from source

## Room on the tablet

Scribarium takes about 40 MB. InkFoundry keeps the old copy until an update is in place, so an update needs about twice that for a moment.

Each Wikipedia article you open is kept with its pictures and is not in that figure. The few measured across these apps took 0.5 to 4 MB each. Nothing kept is removed by itself, so it grows as you read. The app does not watch the room left. On a full tablet a new article does not open; nor can what you write be saved. If you mean to read a lot, about 500 MB free is a sensible amount: room for more than a hundred at the larger size.

To clear only the saved articles, open InkFoundry 1.13.0 or later, press More beside the app, then Clear what it saved; the button shows once there is enough to be worth it. Your handwritten notes, bookmarks and settings stay. Reading an article again then needs Wi-Fi, since it is fetched afresh.

## Supporting the project

Scribarium is free and stays free. There is no paid tier, no licence key and no
feature held back behind a donation.

<a href="https://www.paypal.com/ncp/payment/M7XJUDDW6MMA8"><img src="assets/donate.png" alt="Donate to Scribarium" width="120"></a>

## Licence

© Oliver Ernster. Scribarium's own code is free software under the GNU General
Public License, version 3 (GPL-3.0); see [LICENSE](LICENSE). A commercial licence
for my own code is also available, separately from the open-source licence: see
[commercial licensing](https://ernster.dev/commercial-licensing.html).

The words, the records and the photographs built in are other people's work and keep their own terms.
So do the `golang.org/x` libraries (BSD 3-Clause) and the DejaVu fonts.
[NOTICE.md](NOTICE.md) says what each licence covers.

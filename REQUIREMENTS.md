# Scribarium: Requirements

Written on 2026-12-26 from the user's plan of the same day. The drawings are approved.

## 1. Introduction

### 1.1 Purpose

The story of writing instruments, from clay to e-paper, for the reMarkable Paper Pro. It lets the reader go from a pen in a
museum to the kind of pen it is, to the way it works, to the people who made it, to the ink it
carries and the surface it marks; a small laboratory lets the reader work the figures. Each
statement says who makes it. Everything but the full articles is built in, so it needs no network.

### 1.2 Intended audience

Whoever reads it on the tablet and whoever builds and maintains it.

### 1.3 Scope

Four phases. **All are in scope.** Each phase ends in a release; work on the next one starts
after it.

| Phase | Release | Subjects |
|---|---|---|
| 1 | 1.0.0 | Collection, Mechanisms, Timeline, Makers, Inks, Surfaces, Science, Laboratory (capillary rise, flow, bending), handwritten notes, an object of the day |
| 2 | 1.1.0 | My desk: the reader's own pens, inks, papers and writing sessions; Laboratory: ink soaking along paper, pressure and drag |
| 3 | 1.2.0 | Laboratory: depth of colour, a trace of the reader's own pen on this tablet; a map of where the objects were made |
| 4 | 1.3.0 | A lookup of 427 makers by craft, name and country |

Won't this time:

- Newer data by download: newer data comes with a new version of the app.
- A list of what was read lately: Bookmarks serve that.
- Links to Chronarium, InkEpoch or InkMatter: none of them has to be there.
- Logos, pictures of products and whether a firm still trades; what it sells today.
- Articles in other languages for makers that have no English one.

Out of scope (decided, not deferred):

- A general notebook, recognising handwriting or making fonts.
- Prices, shops, collectors' values, judging whether a pen is genuine.
- A recipe for an ink, advice on repairing a manuscript or on how to hold a pen.
- Any promise that an ink lasts, suits a paper or keeps its colour.
- A figure for a real pen worked out from an ideal tube or an ideal strip.
- Text written or summarised by AI.
- Animation, accounts and telemetry.
- Choosing the layout by hand: it follows the way the tablet is held (FR-008).

### 1.4 Definitions

| Term | Meaning |
|---|---|
| Tablet | The reMarkable Paper Pro this runs on |
| AppLoad | Community xovi extension that adds application launchers to the tablet's interface |
| Subject | One part of the app, with a tile of its own on the front page |
| Label | What stands behind what is showing: Sources (words and figures of a named source), Measured (values a named laboratory published), Worked out (the app's own arithmetic) or Schematic (a drawing that explains, not to scale) |
| Object | One thing a museum holds, with its own record |
| Kind | A kind of instrument, such as the quill. It is never an object |
| Family | The kinds that make their mark in the same way. There are 13: Pressed and incised marks; Brushes and their ink; Reed pens and quills; Metal and glass dip pens; Dry sticks and cased cores; Mechanical pencils; Reservoir pens; Rolling-ball pens; Porous points; Drafting and lettering; Copying and remote writing; Digital pens; Tools of the desk. An inkstone stands with the brushes it serves; the last family holds what serves any pen, such as an inkwell or a pen case |
| Replica | An object made later to be like another; always called one |
| Moment | One dated event: something in use, made, invented, patented, sold, adopted, published, founded or found |
| Mechanism | The way one kind of instrument feeds, holds or senses its mark |
| Stage | One of the positions a mechanism passes through, in order |
| Ink | A sort of ink, such as iron gall ink. It is never one bottle |
| Surface | What is written on, such as papyrus |
| Capillary rise | How far a liquid climbs in a narrow tube by itself |
| Contact angle | The angle at which a liquid meets a surface, measured through the liquid. Below 90 degrees it is drawn in; at 90 or more it is not |
| Craft | What a maker made: paper, ink, pens (with nibs, brushes and markers), pencils, typewriters or other |
| Country of a maker | The country of today in which a maker worked, whatever it was called then |
| Kept | Stored on the tablet, readable with no network |

### 1.5 References

- ISO/IEC/IEEE 29148:2018 (requirement quality characteristics)
- National Bureau of Standards, Circular C426, Inks, 1940
- National Bureau of Standards, Research Paper 779, 1935 (ink and the ageing of paper)
- Wikipedia: <https://en.wikipedia.org>
- Wikimedia Commons: <https://commons.wikimedia.org>
- Chronarium: REQUIREMENTS.md, the nearest app in shape
- WildFolio: REQUIREMENTS.md (notebook and journal), InkMatter: REQUIREMENTS.md (figures worked by the app)
- InkBoard: REQUIREMENTS.md, FR-030 and FR-043 (turning), NFR-COLOUR-002 (colours)

## 2. Overall description

### 2.1 Product perspective

An AppLoad application beside Chronarium, CurioVault, InkBoard, InkCosmos, InkEpoch, InkFromage,
InkGem, InkMatter, Inkquirer and WildFolio, sharing their code through the
`reMarkablePro-common` module.

### 2.2 User classes

One: the reader.

### 2.3 Operating environment

The tablet as measured in InkBoard's section 2.3: aarch64, AppLoad 0.6.0 on xovi, one
1620 × 2160 qtfb surface in RGB565, taps in surface pixels and a rotation code on connecting
and on every turn. The marker's own device gives position, pressure and tilt, as WildFolio's
notebook reads them.

The sources, measured on a computer on 2026-12-26:

| Source | What it gives | Measured |
|---|---|---|
| Open museum collections and Wikimedia Commons | Objects with their record and a photograph | 158 objects held by 23 museums, besides a find record and two pieces whose holder the label does not settle |
| Wikipedia, patents | Kinds, moments, makers | 81 kinds, 119 moments and 40 makers. A third of the sentences have no footnote on Wikipedia; one its editors have marked as doubtful is left out |
| Wikipedia, seven expired patents | How instruments work | 30 mechanisms in 236 sentences |
| Wikipedia, Wikidata | Makers to look up | 387 besides the 40: 298 with sentences of their English article, 89 with facts alone |
| Drawings set out for this app | Mechanisms stage by stage | 9 drawings, 47 stages, each checked for parts that lie over one another. Most sizes were chosen for the drawing and are not those of a real pen |
| Wikipedia, the National Bureau of Standards | Inks | 24, with 19 photographs |
| The same | Surfaces | 20, with 16 photographs |
| The same | Principles | 35 |
| Wikipedia | The formulas of the laboratory | 7 experiments, 53 worked cases, each worked in two ways that agree to 1.4 parts in 1,000,000,000 |

The counts are those of the research. What the app ships is counted again when its data are made.

### 2.4 Constraints

- C-1: The application runs under AppLoad 0.6.0 on xovi. Its launcher is named "Scribarium";
  its folder is `/home/root/xovi/exthome/appload/scribarium`.
- C-2: All application files live under `/home`.
- C-3: No API keys: every source is free and keyless.
- C-4: No user-specific data in source code, documentation or tests.
- C-5: Code the other apps share comes from `reMarkablePro-common` through a `replace`
  directive to the sibling folder; a piece a second app needs moves there rather than being
  copied.
- C-6: Clean architecture as in the other apps: ui → application → domain ←
  infrastructure, held by structural tests; domain and application at 100% coverage.
- C-7: All data is built into the application. Commands run by the maintainer make it from
  named versions of the sources, each checked by its SHA-256 or its revision.
- C-8: No data or picture is released until its source's terms allow it to be passed on,
  commercially as well.
- C-9: Go only: no Python, no C or C++ on the tablet or in the commands.
- C-10: Quantities are held in SI units; the unit is part of the type's name.

### 2.5 Assumptions and dependencies

| ID | Assumption | Checked by | Confirm by |
|---|---|---|---|
| A-1 | Photographs of small nibs and dark pens read well on the panel | The user, on the tablet | The first build shown on the tablet |
| A-2 | A filling system is clear as still drawings, one tap apart | The user, on the tablet | The first build shown on the tablet |

## 3. Requirements

Priorities use MoSCoW: Must, Should, Could, Won't. Within a phase every requirement is
needed for that phase's release.

### 3.1 Functional requirements: every subject

**FR-001 Front page** (Must, phase 1)
Scribarium shall show a front page with one tile for each subject in that release; a tap on a
tile opens its subject.
Acceptance: 1.0.0 shows eight tiles; 1.1.0 shows nine, My desk among them.

**FR-002 Label of a page** (Must, phase 1)
Scribarium shall show on every subject's page the word Sources, Measured, Worked out or Schematic
for what is showing; My desk says Yours and the trace of a pen Measured here.
Acceptance: inspection of the golden images of every subject in both layouts.

**FR-003 Credit** (Must, phase 1)
Scribarium shall name on every subject's page the source of its figures, words and pictures with
their licence; a photograph also names its maker or the museum that gives it.
Acceptance: inspection of the golden images.

**FR-004 About these figures** (Must, phase 1)
When the reader taps About these figures in the corner menu, Scribarium shall show the subject's
sources, their versions and licences, what they leave out and the day they were read.
Acceptance: a test finds every source on the page of each subject that uses it.

**FR-005 Missing value** (Must, phase 1)
If a source has no value for a figure, then Scribarium shall write "not known" in its place.
Acceptance: an object whose record names no maker shows "not known".

**FR-006 Bookmarks** (Must, phase 1)
Scribarium shall list the bookmarks, the latest first, offer "Keep this page" above them and a
cross on each that removes it; a tap on one shows that page.
Acceptance: a bookmark is there after a restart and shows the same page.

**FR-007 Bookmark not saved** (Must, phase 1; the failure path of FR-006)
If a bookmark cannot be saved, then Scribarium shall say so on the screen and log the reason.
Acceptance: with the folder read-only, the words are shown.

**FR-008 Layout follows the tablet** (Must, phase 1)
When AppLoad reports a rotation, Scribarium shall draw whatever is showing again in the
landscape layout for codes 1 and 2 and in the portrait layout for codes 0 and 3, keeping the
object, the choices, the stage, the settings of an experiment and an article's page.
Acceptance: a test per screen turning a fake screen and then tapping a control of the new
layout.

**FR-009 Start on the front page** (Must, phase 1)
When Scribarium starts, it shall show the front page. When the reader taps a subject's tile,
Scribarium shall show the page that subject opens on. Until it is closed, the choices made in
the Collection and the settings of each experiment stay as they were left.
Acceptance: set the tube to 50 micrometres, go to the front page, open the tube: it is still 50.

**FR-010 Corner menu** (Must, phase 1)
Scribarium shall offer in the shared corner menu: About these figures, About, Licence, Close
Scribarium and Back.
Acceptance: Close returns to the tablet's interface.

**FR-011 Words shown** (Must, phase 1)
Scribarium shall describe each object, kind, mechanism, person, moment, ink, surface and principle with whole
sentences of its source, unchanged, taken from a revision or a page that is recorded.
Acceptance: a test compares every built-in sentence with its recorded source.

**FR-012 Read about it** (Must, phase 1)
When the reader taps "Read about it", Scribarium shall show the Wikipedia article of what is
showing in the shared reader (its credits at the end) and keep it with its pictures. A page with
no such article offers no such button.
Acceptance: Back returns to the same page; the article opens again with the network off.

**FR-013 Article that cannot be had** (Must, phase 1; the failure path of FR-012)
If an article is not kept and cannot be fetched, then Scribarium shall say on the page whether
Wi-Fi is needed, Wikipedia is busy or it has no such article.
Acceptance: with the network off, the page says that Wi-Fi is needed to read it the first time.

**FR-014 Find** (Must, phase 1)
When the reader enters letters on the shared keys, Scribarium shall list the objects, kinds,
mechanisms, people, moments, inks, surfaces and principles that match: a word of the name starting with them, of
another name it goes by, of a maker or of a museum's own number. Accents count for nothing.
Acceptance: "papy" lists papyrus; "biro" lists the ballpoint.

**FR-015 Nothing found** (Must, phase 1; the failure path of FR-014)
If nothing matches, then Scribarium shall say so and keep what was entered.
Acceptance: "zzz" shows the words.

**FR-016 Notes by hand** (Must, phase 1)
When the reader taps Notes on a page about one object, kind, mechanism, person, moment, ink,
surface or principle, Scribarium shall open the shared notebook for it; everything written is listed from
Bookmarks. A page about no one of them offers no Notes.
Acceptance: a note on an object is there after a restart; the list of objects has no Notes.

**FR-017 Ink that cannot be saved** (Must, phase 1; the failure path of FR-016)
If a note cannot be saved, then Scribarium shall say so on the notebook's page and keep the ink
on the screen.
Acceptance: with the folder read-only, the words are shown and the strokes stay.

**FR-018 Words in English** (Must, phase 1)
Scribarium shall show everything in English but proper names. If Wikimedia's record of a drawing
in an article says that its words are in another language, then Scribarium shall leave it out.
Acceptance: no figure's words are in another language.

**FR-019 Object of the day** (Must, phase 1)
Scribarium shall show on the front page one object that has a strong photograph. It shall be the
same one all day, change at midnight by the tablet's clock and need no network.
Acceptance: the same date gives the same object on every start; none comes twice before each has
come once.

### 3.2 Phase 1: Collection

**FR-020 The families** (Must)
The Collection shall open on the families in the order of how the mark is made, from what is pressed
into clay to what is sensed by a screen; each has a photograph of one of its objects, its name, how
it marks and its numbers of kinds and objects. Where a family has no object the card says "no object
here". Objects that belong to none of them stand on a card of their own, "In no family". A tap on a family opens its kinds, each with
a photograph and its number of objects; one without objects is shown as FR-022 has it. Objects of the
family whose record does not tell their kind stand on a card after the kinds.
Acceptance: the numbers equal those a test counts in the data; every kind is reached from one family;
a test finds something to see on the card of every kind.

**FR-021 One kind** (Must)
Scribarium shall show for a kind of instrument its words, a photograph of an object of that kind, how
it marks, its objects, its mechanism, its people and the inks and surfaces a source joins to it, each
of which a tap opens.
Acceptance: Quill leads to the cut quill's mechanism, to iron gall ink and to parchment.

**FR-022 A kind with no object** (Must; the failure path of FR-021)
If the collections hold no object of a kind, then Scribarium shall show a free photograph that tells
of the kind, else the drawing of its mechanism, with a word for what that is; it shall say "no museum
object of this kind here" on the page of the kind and give no number of objects on its card. It shall
show no other kind's object as if it were one.
Acceptance: a test finds an object, a photograph or a drawing for every kind, never two of them.

**FR-023 The objects** (Must)
Scribarium shall show objects by date, twelve to a page, each with its photograph, its name, its
date as its museum writes it and its museum.
Acceptance: the 158 objects fill 14 pages; a test finds each of them once.

**FR-024 Choosing** (Must)
When the reader taps Choose, Scribarium shall offer family, part of the world, century and
museum. Within one of them an object has to fit any of the choices made; between them it has to
fit all. The number that fit shows before the list is opened. "In no family" and a century "Not known"
are choices too, so that no object is out of reach.
Acceptance: Brushed with East Asia lists only what fits both.

**FR-025 Nothing fits** (Must; the failure path of FR-024)
If no object fits, then Scribarium shall say so, keep the choices and offer to clear them.
Acceptance: Ball with the 15th century shows the words.

**FR-026 One object** (Must)
Scribarium shall show an object's photograph whole, its maker, its date, where it was made, its
materials, its size, its museum and the museum's own number as the record gives them, its words
where a source has any and its kind, mechanism and people, each of which a tap opens. The kind stands
above the name, so that a title that does not say what the thing is does not leave the reader guessing.
Acceptance: every object names its museum or says "not known"; its date reads as the record's; a
maker the record doubts is shown with the record's own words of doubt.

**FR-027 A replica says so** (Must)
If an object is a replica, a reconstruction, a model or a drawing, then Scribarium shall write
that word under its name on its own page and in every list.
Acceptance: a test finds the word for every object whose record is not of an original.

**FR-028 Where it is now** (Must)
Scribarium shall name the museum that holds an object as the holder and shall never say that it
is on display.
Acceptance: a test finds no such words in the data.

**FR-029 Side by side** (Must)
When the reader taps Compare, Scribarium shall show two or three objects side by side in rows of
one order: date, made in, maker, family, materials, size, museum.
Acceptance: three objects in both layouts.

### 3.3 Phase 1: Mechanisms

**FR-030 The mechanisms** (Must)
Scribarium shall list the mechanisms in six groups: points that are cut or pressed, nibs and feeds,
ways of filling, pencils, balls with fibres and brushes, sensed pens with their screens.
Acceptance: at least 25; each stands in one group.

**FR-031 One mechanism** (Must)
Scribarium shall show for a mechanism a drawing of its own marked Schematic with its parts named,
its words and the kinds, people and principles joined to it, each of which a tap opens.
Acceptance: a test finds a name for every numbered part.

**FR-032 Stage by stage** (Must)
Where a mechanism was set out in stages, Scribarium shall show them one at a time; two arrows step to
the one after and the one before, the last leading to the first. Arrows on the drawing show which way
ink, air and parts move, ink and air told apart by the word beside each. A stage no source has a
sentence for shows its title alone.
Acceptance: the piston filler draws ink in as the piston goes away from the nib.

**FR-033 No motion held** (Must; the failure path of FR-032)
If a mechanism was not set out in stages, then Scribarium shall show one still drawing with no arrows
to step. Before release each of these drawings is compared with a published figure or description,
named in the data; one that cannot be is left out.
Acceptance: the cut quill shows no stages.

**FR-034 Drawn, not measured** (Must)
Scribarium shall say on each such page that the drawing explains, that it is not to scale and that it
is not of any one maker's pen.
Acceptance: inspection of the golden images.

**FR-035 Sensing is not showing** (Must)
Scribarium shall give the pen that is sensed and the electronic paper that shows its mark a page each;
it shall say nothing about the inside of the tablet's own marker but what a source says.
Acceptance: a test finds no sentence about the tablet with no source.

### 3.4 Phase 1: Timeline

**FR-040 Through time** (Must)
Scribarium shall list the moments in order, each with its date as its source writes it, what sort
of event it is and where; the reader may choose a part of the world or a sort of event. The sorts are:
used, made, invented, patent filed, patent granted, struck down by a court, shown, sold, adopted,
published, founded, found and destroyed. A moment whose only sentence Wikipedia's editors have marked is left out.
Acceptance: "about 1500 BC" stays as it is.

**FR-041 Parts of the world side by side** (Must)
Scribarium shall draw above the list one line of time for each part of the world with a mark for
each moment, so that what happened at once in two places stands one above the other. The scale of
the line is written on it. The dates showing stay when the
lines change. Marks with no room beside one another shall be drawn as one with their number.
Acceptance: a tap on a line chooses that part of the world.

**FR-042 One moment** (Must)
Scribarium shall show a moment's date, place, sort, words and source; it leads to the kind, the
people and the object it is about where one is held.
Acceptance: a patent for a pen leads to the person it was given to.

**FR-043 Sources that differ** (Must)
Where two sources give a moment different dates, Scribarium shall show both, each with its source.
Acceptance: a test finds both dates for every moment the data marks so.

**FR-044 One sort of event is not another** (Must)
Scribarium shall show the day a patent was filed apart from the day it was granted; it shall never
write that something was invented where its source says that it was used, patented, sold or adopted.
Acceptance: a test finds the sort of every moment in its data and none left out.

### 3.5 Phase 1: Makers

**FR-050 The makers** (Must)
Scribarium shall list the people in the order they lived, with the firms after them; a button goes to
the first firm.
Acceptance: 29 people, ten firms and one legend, called one, are each in the list once; they come from 7 parts
of the world.

**FR-051 One person** (Must)
Scribarium shall show a person's portrait where a free one is held, dates as printed and words; it
leads to the kinds, moments, mechanisms and objects joined to them, each of which a tap opens. An
object is joined to a person only if its record names them as its maker, in the maker's field or in
the object's own title, with no doubt. A replica is never joined as the person's own work.
Acceptance: a test compares every object joined to a person with the maker in its record.

**FR-052 No portrait** (Must; the failure path of FR-051)
If no free portrait of a person is held, then Scribarium shall write "no portrait"; it shall draw
no likeness. A picture whose sitter or whose licence is in doubt counts as none. One made after
anyone could remember the person carries the words "imagined later".
Acceptance: a test finds either a licensed portrait or those words for every person.

**FR-053 Credit that is disputed** (Must)
Where a source says that an invention is claimed for more than one person, Scribarium shall show
that sentence on the page of each of them.
Acceptance: a test finds the sentence on the page of each person it names.

**FR-054 No shop window** (Must)
Scribarium shall show for a firm its history and its objects; it shall show no price, no product for
sale and no claim that it was the first or the best but in the words of a source that is not the firm.
Acceptance: a test finds no firm's own site among the sources of such a sentence.

### 3.6 Phase 1: Inks

**FR-055 The inks** (Must)
Scribarium shall list the inks in four groups: those of pigment, those that change after writing,
those of dye and those made for a modern pen.
Acceptance: at least 20 inks, each in one group.

**FR-056 One ink** (Must)
Scribarium shall show an ink's words, a photograph where a free one is held, the measured values a
source gives with the conditions they were measured under and the instruments and surfaces joined to
it, each of which a tap opens. How it stands light, water and time are three lines, never one.
Acceptance: a value with no temperature in its source says "temperature not known".

**FR-057 Not a recipe** (Must)
Scribarium shall name what an ink is made of; it shall give no amounts and no steps to make one.
Acceptance: a person reads every sentence of the inks before release.

**FR-058 Where sources differ about an ink** (Must)
Where two sources say different things about an ink, Scribarium shall show both, each with its source.
Acceptance: Prussian blue shows that it is called very fast to light by one and said to fade by another.

**FR-059 Colour is not matched** (Must)
Scribarium shall write on every ink's page "The ink's true colour is not shown."
Acceptance: inspection of the golden images.

### 3.7 Phase 1: Surfaces

**FR-060 The surfaces** (Must)
Scribarium shall list the surfaces in four groups: earth and stone, plants and skins, paper, coated
and electronic.
Acceptance: at least 18 surfaces, each in one group.

**FR-061 One surface** (Must)
Scribarium shall show a surface's words, a photograph where a free one is held, its measured values
with their conditions and the instruments and inks joined to it, each of which a tap opens.
Acceptance: papyrus leads to the reed pen.

**FR-062 No photograph** (Must; the failure path of FR-056 and FR-061)
If no free photograph of an ink or a surface is held, then Scribarium shall write "no photograph".
Acceptance: a test finds either a licensed photograph or those words for every one.

### 3.8 Phase 1: Science

**FR-063 The principles** (Must)
Scribarium shall list the principles in five groups: how a liquid climbs and flows, how a point bends
and rubs, how a mark dries and stays, what light does to it and how a pen is sensed.
Acceptance: at least 30 principles, each in one group.

**FR-064 One principle** (Must)
Scribarium shall show a principle's words, its formula where it has one with each letter explained
and a drawing marked Schematic where one is made; it leads to the experiment, the mechanisms and the
inks that show it.
Acceptance: the page on capillary rise leads to that experiment.

**FR-065 A pencil's grade is not a measure** (Must)
Scribarium shall chart the measured hardness of pencil leads by grade and say that the grades of two
makers need not agree, that the paper was not reviewed by others and that its B is softer than its 2B.
Acceptance: inspection of the golden images.

### 3.9 Phase 1: Laboratory

**FR-070 The experiments** (Must)
Scribarium shall list the experiments of that release, each with a small drawing and one line on
what it answers.
Acceptance: 1.0.0 shows three; 1.1.0 shows five; 1.2.0 shows eight.

**FR-071 Every experiment** (Must)
Scribarium shall show on every experiment its settings with their units, its result, a chart or a
drawing, its formula, what it takes for granted, its source and Reset; what it shows is labelled
Worked out.
Acceptance: Reset gives the settings of the first start.

**FR-072 Limits of a setting** (Must; the failure path of FR-071)
If a step would take a setting past its limit, then Scribarium shall leave it at the limit and
write the limit beside it.
Acceptance: a tube's radius never reaches 0.

**FR-073 Capillary rise** (Must)
When the reader sets a tube's radius, a surface tension, a contact angle, a density and the gravity,
Scribarium shall show how far the liquid stands above or below the level outside and chart that
height against the radius.
Acceptance: 0.1 mm, 72 mN/m, 0 degrees, 1,000 kg/m³ and 9.80665 m/s² give 146.84 mm; 100 degrees with
water at 20 °C gives 25.807 mm below.

**FR-074 Neither up nor down** (Must)
If the contact angle is 90 degrees, then Scribarium shall show 0 and say that the liquid is neither
drawn in nor pushed out.
Acceptance: the result is 0 itself and not a very small number.

**FR-075 Where the tube is too wide** (Must; the failure path of FR-073)
If the radius is more than a tenth of the liquid's capillary length, then Scribarium shall say that
the formula no longer holds well.
Acceptance: a radius of 1 mm with water shows the words; one of 0.1 mm does not.

**FR-076 Flow in a channel** (Must)
When the reader sets a channel's radius, its length, a pressure and a viscosity, Scribarium shall show
the flow, its mean speed and its Reynolds number; it shall chart the flow against the radius and say which density it takes for granted.
Acceptance: 50 µm, 10 mm, 1,000 Pa and 2 mPa·s give 0.12272 µL/s; half the radius gives a sixteenth;
a pressure below 0 gives the same flow the other way.

**FR-077 Where the flow is not smooth** (Must; the failure path of FR-076)
If the Reynolds number is 2,300 or more, then Scribarium shall say that the formula no longer holds.
Acceptance: a test on both sides of 2,300.

**FR-078 Bending** (Must)
When the reader sets the length, width and thickness of a flat strip, its stiffness and a force on
its end, Scribarium shall show how far the end moves and the stress at its root.
Acceptance: 5 mm, 1 mm, 0.2 mm, 100 GPa and 0.05 N give 31.25 µm and 37.5 MPa; twice as thick bends an
eighth as far.

**FR-079 Where the bend is too large** (Must; the failure path of FR-078)
If F L² / (E I) is more than 0.25, then Scribarium shall say that the answer is more than 0.7% too high.
Acceptance: a test on both sides of 0.25.

**FR-080 Not a pen** (Must)
Scribarium shall say on every experiment that it is of an ideal tube or strip: it tells neither how
much a pen writes nor how wide its line is nor what force is safe for a nib.
Acceptance: inspection of the golden images.

### 3.10 Phases 2 and 3

Each page is drawn in both layouts for the user's approval before it is built. FR-002 to
FR-005, FR-011 to FR-018, FR-071, FR-072 and FR-080 hold for each.

**FR-090 My pens, inks and papers** (Must, phase 2)
When the reader adds a pen, an ink or a paper of their own, Scribarium shall keep its name, its kind,
its maker, its nib or tip, the date and a note by hand; a kind Scribarium does not hold may be entered
in the reader's own words.
Acceptance: an entry is there after a restart; an update of the app leaves it as it was.

**FR-091 A writing session** (Must, phase 2)
When the reader writes down a session, Scribarium shall keep the pen, the ink, the paper, the date,
how it flowed, how smooth it felt and how far it feathered as chosen words, one to five stars if
wanted and a sample by hand.
Acceptance: the sessions of one pen are listed on its page.

**FR-092 A sample is of this tablet** (Must, phase 2)
Scribarium shall write beside every sample that it was drawn on the tablet and does not show the ink.
Acceptance: inspection of the golden images.

**FR-093 Taking an entry away** (Must, phase 2)
When the reader asks to delete an entry, Scribarium shall ask first, naming it and what goes with it.
Acceptance: "No" leaves the file as it was.

**FR-094 An entry that cannot be saved** (Must, phase 2; the failure path of FR-090 and FR-091)
If an entry cannot be saved, then Scribarium shall say so and keep what was entered on the screen.
Acceptance: with the folder read-only, the words are shown.

**FR-095 Ink soaking along paper** (Must, phase 2)
When the reader sets a pore's radius, a surface tension, a contact angle and a viscosity, Scribarium
shall chart how far the liquid has gone against the time.
Acceptance: water in a pore of 1 µm goes 6.0332 mm in 1 s and twice as far in 4 s.

**FR-096 Not drawn in** (Must, phase 2; the failure path of FR-095)
If the contact angle is 90 degrees or more, then Scribarium shall say "not drawn in" and draw no
curve; it shall say that common copy paper meets water at about 100 degrees.
Acceptance: 90 and 100 degrees show the words.

**FR-097 Pressure and drag** (Must, phase 2)
When the reader sets a force, the width of a point and a friction number, Scribarium shall show the
pressure and the drag; it shall say that the true contact is smaller and not known.
Acceptance: 1 N on 0.5 mm gives 5.093 MPa; at a friction number of 0.2 the drag is 0.2 N whatever the width.

**FR-098 Depth of colour** (Must, phase 3)
When the reader sets a dye's strength, its concentration and a depth, Scribarium shall show how much
light of one colour gets through; it shall say that the inputs are not those of a real ink.
Acceptance: 10,000 L/(mol cm), 0.0001 mol/L and 1 cm let 10% through.

**FR-099 Paper that aged under ink** (Must, phase 3)
Scribarium shall chart how much of its folding strength each of seven papers kept after 72 hours at
100 °C, bare and under three inks, as the National Bureau of Standards measured it in 1935.
Acceptance: the chart equals the printed table, its 0 included.

**FR-100 The trace of a pen** (Must, phase 3)
When the reader writes on the page for it, Scribarium shall show the length, time, mean speed and the
number of points a second of that writing and chart its pressure as the marker's own count, from 0 to
4,096, never in newtons.
Acceptance: points at (0, 0), (3, 4) and (6, 8) mm over 0.02 s give 10 mm and 500 mm/s; one point alone
shows "not known".

**FR-101 Only on that page** (Must, phase 3)
Scribarium shall read the pen's trace on that page alone and keep it only when the reader asks.
Acceptance: `TestATraceIsGone` finds nothing written after leaving the page.

**FR-102 Where they were made** (Must, phase 3)
Scribarium shall draw a map with the countries filled by how many of the objects were made there; it
shall say that the numbers count this collection.
Acceptance: an object with no country in its record stands in a list beside the map; every number has
its key on the page.

### 3.11 Phase 4: Look up a maker

**FR-103 The way in** (Must, phase 4)
Scribarium shall show a button "Look up" on every page of the list of Makers, "Paper makers" on every
page of the list of Surfaces and "Ink makers" on every page of the list of Inks. Each opens the
lookup: the first at paper, the others at their own craft.
Acceptance: each button opens the list of its craft.

**FR-104 The list** (Must, phase 4)
Scribarium shall list the makers of the chosen craft from A to Z by the name each is filed under, with
the years and the country, in two columns read downwards.
Acceptance: paper has 208 makers, ink 31, pens 93, pencils 45, typewriters 44, other 55; each is on
one page of its list; James Whatman stands under W; "Järvenoja" is filed under J.

**FR-105 In more than one craft** (Must, phase 4)
Where a maker made things of several crafts, Scribarium shall list it in each of them.
Acceptance: Pelikan is in ink and in pens.

**FR-106 The letters** (Must, phase 4)
Scribarium shall show the letters under which the list has a maker, with those on the page in white on
black. When the reader taps one, Scribarium shall show the page on which it starts.
Acceptance: every letter of paper leads to the page that has its first maker.

**FR-107 One page needs no letters** (Must, phase 4; the failure path of FR-106)
If the whole list fits on one page, then Scribarium shall leave out the letters, the count of pages and
the buttons that turn them.
Acceptance: paper in Germany, 18 makers, shows none of these.

**FR-108 By country** (Must, phase 4)
When the reader taps the button for the country, Scribarium shall show the countries that have a maker
of the craft, each with its count, with "All countries" first. A tap on one shows its makers. The chosen
country stays while the reader changes craft.
Acceptance: paper offers 39 countries; a maker of two countries stands under both.

**FR-109 Never an empty list** (Must, phase 4; the failure path of FR-108)
While a country is chosen, Scribarium shall leave out the crafts with no maker in it. If a bookmark
names a craft, a country or a maker that is not held, then Scribarium shall show the whole list of the
craft; for a craft that is not held, that of paper.
Acceptance: every craft in every country it offers has at least one maker.

**FR-110 The page of a maker** (Must, phase 4)
Scribarium shall show the years, what was made, the quoted sentences, the country, the seat or place,
the founder where held, up to six firms of the craft founded next before and after, a way to the makers
of the craft and one to those of the country.
Acceptance: every one of the 387 pages fits in both layouts with no word cut; every way opens a page.

**FR-111 A person was not founded** (Must, phase 4; the failure path of FR-110)
If the maker is a person or has no year, then Scribarium shall leave out the firms founded near then.
A maker with no year shows "dates not known".
Acceptance: a test finds no such list on the page of a person.

**FR-112 Facts without words** (Must, phase 4; the failure path of FR-110)
If no sentence about a maker is held, then Scribarium shall say so and show the facts with their
source; it shall write no words of its own.
Acceptance: 89 makers have that line; each has its source.

**FR-113 The way through** (Should, phase 4)
Scribarium shall let the arrows on a maker's page go through the list it was opened from; the way back
shall lead to that list at that maker.
Acceptance: from paper in China, the arrows go round its makers and back shows China's list.

**FR-114 Find knows them** (Should, phase 4)
Scribarium shall find each maker by name and by founder.
Acceptance: "frenckell" and "haggman" each find the Frenckell paper mill.

**FR-115 Ended, not closed** (Must, phase 4)
Scribarium shall say "ended" of a firm's last year, since the record does not tell a closing from a
sale or a merger.
Acceptance: a test finds "closed" in no label of a maker.

### 3.12 Non-functional requirements

| ID | Requirement | Measured by |
|---|---|---|
| NFR-SPEED-001 | From a tap to the frame handed to AppLoad takes at most 2 seconds on every page; the panel's own redraw is not counted | A timing run on the tablet |
| NFR-START-001 | A page shows within 5 seconds of launch | Stopwatch on the tablet |
| NFR-ACCURATE-001 | Every built-in value equals its source's, digit for digit, unit conversions aside | Making the data again, which must give the same files |
| NFR-ACCURATE-002 | Every result of the laboratory agrees with the reference values, worked out apart from the app in 60 digits, to 1 part in 10,000,000,000 | A table of cases in the domain's tests |
| NFR-DIGITS-001 | No value shows more digits than its source gives; a result shows at most five | A test over every value shown |
| NFR-GEOMETRY-001 | In every stage of a drawing no part lies over another by more than the width of a drawn line. A pair that is made to pass into one another is named in the data | A test that steps each through its stages |
| NFR-COLOUR-001 | Every colour drawn is one of ff0000, ff8000, ffff00, 00ff00, 00ffff, 0000ff and 8000ff, black, white or a grey; photographs keep their own | A test over the theme |
| NFR-COLOUR-002 | Text on a colour is black or white, whichever has the higher WCAG 2 contrast | A test over the theme |
| NFR-COLOUR-003 | The screen is opened in AppLoad's content refresh mode, without which the panel shows green as grey | The shared `qtfb` test |
| NFR-COLOUR-004 | Nothing is told by colour alone: parts carry numbers, lines differ in their dashes | Greyscale review of the golden images |
| NFR-LEGIBLE-001 | Sentences, buttons and figures are at least 34 px, labels, notes and credits at least 30 px | Inspection of the golden images |
| NFR-NET-001 | Nothing is fetched except an article the reader asks for | A test counting requests |
| NFR-AWAKE-001 | The tablet is kept awake only while an article is being fetched, for at most 30 seconds after it ends | The shared `awake` tests |
| NFR-DATA-001 | Losing power during a save leaves the file as it was before or after it, never part of each | The shared atomic write's test |
| NFR-PRIV-001 | Nothing leaves the tablet but requests for articles and pictures, each naming the app, its version and its public page, with nothing about the reader | A test of the request |
| NFR-LOG-001 | Failures go to a log under `/home`, capped as the other apps' is | The shared runtime's test |

Not claimed: that it holds every important pen or that its objects stand for the whole world.
Both are said in About these figures.

### 3.13 External interfaces

- Wikipedia's MediaWiki API and page HTML; Wikimedia Commons by picture name.
- AppLoad's qtfb protocol and the marker's device through the shared module.

### 3.14 Data requirements

- **Objects:** the museum, its number, name, maker, date, place, materials and size as the record
  writes them; what it is (original, replica, reconstruction, model, drawing); family, kind,
  words, photograph.
- **Kinds, mechanisms, people, moments, inks, surfaces, principles:** a stable name, words with their
  source, what each leads to. A moment also has its date as printed, a year to sort by, how exact it
  is, its sort and its place.
- **Makers to look up:** crafts, countries, the name each is filed under, seat, place and founder where the
  source gives them; the revision of the article its sentences are from or of the record its facts are from.
- **Measured values:** the figure as printed, its unit, the temperature and method where the source
  gives them. What is missing stays missing.
- **Drawings in stages:** the outline of every part and its place at every stage.
- **Photographs:** each with its maker or museum, its page and its licence.
- **State kept on the tablet:** bookmarks, notes, the pens as last left and articles; from 1.1.0 the
  reader's own entries. They stay until the reader deletes them; no update removes them and there is
  no storage limit.

## 4. Other requirements

### 4.1 Legal

The app's own code is GPL-3.0. Each source keeps its own terms, which NOTICE.md sets out:

| Source | Terms | Used |
|---|---|---|
| Open museum collections | CC0, public domain, CC BY or CC BY-SA, object by object | Records and photographs. The Metropolitan Museum of Art 57, Cleveland Museum of Art 21, Rijksmuseum 12, National Museum of African American History and Culture 9, National Museum of American History 9, Cooper Hewitt, Smithsonian Design Museum 9, The Walters Art Museum 7; one to six each from Musée Postes restantes, Tropenmuseum, J. Paul Getty Museum, Museu Paulista, National Museum of Asian Art, Vanderbilt University Fine Arts Gallery, Computer History Museum, National Air and Space Museum, Wellcome Collection, Brooklyn Museum, Museo Egizio, Turin, Henan Museum, Ethnologisches Museum, Berlin, Royal Ontario Museum, Los Angeles County Museum of Art and Norsk Folkemuseum |
| Wikimedia Commons | Public domain, CC0, CC BY or CC BY-SA, picture by picture | Photographs, each with its maker, its licence and links to both |
| Wikipedia | CC BY-SA 4.0 | Sentences, formulas and articles, each from a recorded revision |
| National Bureau of Standards | Free to reprint with the credit "Republished courtesy of the National Institute of Standards and Technology" | Sentences and the ageing of paper |
| Expired patents of the United States | Out of force and out of copyright | Sentences on five mechanisms; the drawings of nine follow them |
| Preprint 10.21203/rs.3.rs-10448967 | CC BY 4.0 | The hardness of pencil leads |
| Wikidata | CC0 1.0 | Facts of the makers to look up, each from a recorded revision |
| Natural Earth | Public domain | Phase 3's map |

Left out: OpenStax, whose books are for non-commercial use only; pictures the Science Museum Group gives
for non-commercial use only; the figures of a study on how modern inks fade, whose terms could not be read.

Scribarium is not connected with any of them, nor with any maker of pens; it uses no emblem of theirs.

### 4.2 Localisation

English only, in British spelling. A quoted sentence keeps its source's spelling. Years are written
BC and AD but in a source's own words. Find ignores accents.

### 4.3 Risk

A personal reader; FMEA is disproportionate. The main risk is an ideal tube taken for a real pen;
FR-075, FR-077, FR-079 and FR-080 answer it. The next is a patent taken for the first of its kind;
FR-044 and FR-053 answer that.

## Appendix A: Where this differs from the original plan

| Plan | Here | Why |
|---|---|---|
| Brass, parchment, burgundy, green and cobalt | Pure colours on white | Muted shades read as grey on this panel |
| Five destinations, one of them Discover | Eight tiles on a front page with the object of the day | As the other apps |
| Inks, surfaces and makers inside the collection | Subjects of their own | Each is a way in; each is full enough |
| OpenStax for the formulas | Wikipedia at a fixed revision | OpenStax now forbids commercial use |
| Original explanations | Sentences of the sources, unchanged | No text written by AI |
| Reading history | Not kept | Bookmarks serve that |
| Content packs, downloaded and installed | Built into the app | Nothing can be half installed |
| Export of the journal as JSON | Not offered | Entries are plain files on the tablet, as in the other apps |
| Photographs brought in by the reader | Not offered | The shared code has no way to bring one in |
| Compare measured colour spectra | Not offered | No free figures of that sort were found |

## Appendix B: Open questions

| ID | Question | Who | By |
|---|---|---|---|
| None is open | | | |

Settled: Q-1, the counts above; Q-2, writing in another language may stay on an old object or page.

## Appendix C: Traceability

| Requirement | The test that fails when it breaks |
|---|---|
| FR-001 | `cmd/screenshot`: `TestTheScreensMatchTheirGoldens`; `application`: `TestTheMechanismsTile`, `TestTheSubjects`, `TestWhatTheTilesShow`; `ui/app`: `TestCollectionOpens`, `TestLaboratoryOpens`, `TestMakersOpens`, `TestMechanismsOpens`, `TestScienceOpens`, `TestTheInksOpen`, `TestTheSurfacesOpen`, `TestTheTimelineOpens`; `ui/layout`: `TestTheFrontPageIsThatOfTheDrawing`; `tests/fit`: `TestTheFrontPageFits` |
| FR-002 | `cmd/screenshot`: `TestTheScreensMatchTheirGoldens`; `application`: `TestACreditNamesThePatents`, `TestEachSubjectsPage` |
| FR-003 | `cmd/screenshot`: `TestTheScreensMatchTheirGoldens`; `application`: `TestAMakersPage`, `TestAPrinciple`, `TestAnObjectsPage`, `TestBehindTheCollection`, `TestEachSubjectsPage`, `TestEveryObjectIsCredited`, `TestRecordsOfTwoLicences`, `TestTheExperiments`; `infrastructure/sources`: `TestTheWordsAreClean` |
| FR-004 | `cmd/packscribarium`: `TestAGoodListPasses`, `TestTheFontsHaveEveryLetter`; `application`: `TestAboutTheseFigures`, `TestBehindTheCollection`, `TestBehindTheMakers`, `TestWhatTheInksTell`, `TestWhatTheSurfacesTell`, `TestWhatTheTimelineTells`; `infrastructure/sources`: `TestTheCreditsNameEverySource`, `TestTheWordsAreClean` |
| FR-005 | `application`: `TestWhatIsTold`, `TestWhatIsToldOfTheDay`; `infrastructure/packed`: `TestTheObjectsAreClean` |
| FR-006 | `application`: `TestABookmarkOfNothing`, `TestAChoiceStays`, `TestAKeptComparison`, `TestAKeptExperiment`, `TestAKeptMaker`, `TestAMechanismsNotebookAndName`, `TestBookmarks`, `TestWhatAKeptExperimentIsCalled`, `TestWhatTheInksTell`, `TestWhatTheSurfacesTell`, `TestWhatTheTimelineTells`; `ui/app`: `TestBookmarks` |
| FR-007 | `application`: `TestABookmarkThatCannotBeSaved`; `ui/app`: `TestBookmarks` |
| FR-008 | `application`: `TestMovingInTheCollection`; `ui/app`: `TestASettingStays`, `TestCollectionOpens`, `TestLaboratoryOpens`, `TestMakersOpens`, `TestMechanismsOpens`, `TestScienceOpens`, `TestTheInksOpen`, `TestTheObjectOfTheDayOpens`, `TestTheSurfacesOpen`, `TestTheTimelineOpens` |
| FR-009 | `application`: `TestAChoiceStays`, `TestAMechanismLeadsOn`, `TestOpensOnTheFrontPage`, `TestResetIsOfOneExperiment`, `TestTheArrowsOfAMoment`, `TestWhatStaysWithAnotherPage`, `TestWhatTheInksTell`, `TestWhatTheSurfacesTell`; `ui/app`: `TestASettingStays`, `TestBookmarks` |
| FR-010 | `ui/app`: `TestTheMenu`; `tests/fit`: `TestAboutEndsAboveBack` |
| FR-011 | `cmd/packscribarium`: `TestAGoodListPasses`, `TestTheFontsHaveEveryLetter`; `infrastructure/packed`: `TestWhateverHasAPageIsToldOf`; `infrastructure/sources`: `TestEverythingBuiltInIsChecked`, `TestTheWordsAreClean` |
| FR-012 | `application`: `TestAPrinciple`, `TestBesideAPrinciple`, `TestEachSubjectsPage`, `TestRoundTheMakers`, `TestTheWaysFromAKind`; `ui/app`: `TestAPrincipleOpens`, `TestFromAFamilyToAKind`; `tests/fit`: `TestEveryPrincipleFits` |
| FR-013 | `application`: `TestAMechanismsNotebookAndName`, `TestFindingTheScience`, `TestWhatTheInksTell`, `TestWhatTheSurfacesTell`, `TestWhatTheTimelineTells` |
| FR-014 | `application`: `TestAnObjectIsFound`, `TestFindingAFamilyAndAKind`, `TestRoundTheMakers`; `ui/app`: `TestAPrincipleOpens`, `TestFinding` |
| FR-015 | `application`: `TestFindingTheScience`, `TestNothingFound`; `ui/app`: `TestFinding` |
| FR-016 | `application`: `TestNotesOfAKind`, `TestNotesOfTheScience`, `TestRoundTheObjects` |
| FR-017 | the `ui/writing` tests, in reMarkablePro-common (`TestInkThatCannotBeSaved`) |
| FR-018 | the `wikipedia` tests, in reMarkablePro-common (`TestADrawingInAnotherLanguageIsLeftOut`) |
| FR-019 | `application`: `TestTheObjectOfTheDay`, `TestWhatIsToldOfTheDay`; `ui/app`: `TestTheObjectOfTheDayOpens`; `ui/layout`: `TestTheFrontPageIsThatOfTheDrawing`; `tests/fit`: `TestTheFrontPageFits` |
| FR-020 | `application`: `TestListsOfAFamilyAndOfAKind`, `TestMovingInTheCollection`, `TestNoObjectOutsideTheFamilies`, `TestRoundTheObjects`, `TestTheFamilies`, `TestTheKindsOfAFamily`, `TestWhatIsToldOfAFamily`; `domain/collection`: `TestWhatBelongsTogether`; `infrastructure/packed`: `TestWhatIsBuiltIn`; `ui/app`: `TestFromAFamilyToAKind`; `tests/fit`: `TestAnyNumberOfKinds`, `TestCollectionFits` |
| FR-021 | `application`: `TestEveryKind`, `TestListsOfAFamilyAndOfAKind`, `TestTheWaysFromAKind`, `TestTheWaysFromOneToAnother`; `domain/collection`: `TestWhatBelongsTogether`; `infrastructure/packed`: `TestWhateverHasAPageIsToldOf`; `ui/app`: `TestFromAFamilyToAKind`, `TestLeavingAKind`; `tests/fit`: `TestEveryKindFits` |
| FR-022 | `application`: `TestEveryKind`, `TestTheKindsOfAFamily`; `infrastructure/packed`: `TestWhatIsNotHeldAndWhereSourcesDiffer`; `tests/fit`: `TestEveryKindFits` |
| FR-023 | `application`: `TestAnObjectsPage`, `TestEveryObjectByDate`; `ui/app`: `TestChoosingObjects`; `tests/fit`: `TestEveryListOfObjectsFits`, `TestObjectFits` |
| FR-024 | `application`: `TestChoosing`, `TestTheChoices`; `domain/collection`: `TestTheCenturyOfAnObject`; `ui/app`: `TestChoosingObjects`; `tests/fit`: `TestEveryChosenListFits`, `TestTheChoicesFit` |
| FR-025 | `application`: `TestNothingFits`; `ui/app`: `TestChoosingObjects`; `tests/fit`: `TestEveryChosenListFits` |
| FR-026 | `application`: `TestAnObjectsPage`, `TestEveryWayFromAnObject`, `TestTheWaysFromOneToAnother`, `TestWhatAnObjectWorksWith`; `infrastructure/packed`: `TestTheObjectsAreClean`; `ui/app`: `TestAnObjectLeadsOn`; `tests/fit`: `TestObjectFits` |
| FR-027 | `application`: `TestEveryObjectByDate`, `TestTheFamilies`, `TestTheKindsOfAFamily`, `TestWhatIsNoOriginal`; `infrastructure/packed`: `TestTheObjectsAreClean`; `tests/fit`: `TestANoticeTakesItsRoom`, `TestObjectFits` |
| FR-028 | `infrastructure/sources`: `TestTheWordsAreClean` |
| FR-029 | `application`: `TestAFamilyWithNothingToPick`, `TestALongRecordIsShortened`, `TestEveryObjectCanBePicked`, `TestSideBySide`, `TestTwoOrThreeSideBySide`; `ui/app`: `TestComparing`; `tests/fit`: `TestCompareFits`, `TestPickFits` |
| FR-030 | `application`: `TestEveryMechanismIsInOneGroup`, `TestTheSmallDrawings`; `domain/mechanisms`: `TestTheList`; `infrastructure/packed`: `TestTheDrawings`, `TestWhatIsBuiltIn`, `TestWhateverHasAPageIsToldOf`; `ui/app`: `TestTheStagesOneTapApart`; `ui/paint`: `TestANameWithNoRoomIsReported`; `tests/fit`: `TestMechanismsFitWithSomeLeftOut`, `TestMechanismsFits` |
| FR-031 | `application`: `TestAMechanismLeadsOn`, `TestEveryNumberedPartHasAName`, `TestTheWaysFromOneToAnother`, `TestWhatIsTold`; `domain/mechanisms`: `TestAStageIsDrawnWhole`; `ui/app`: `TestAMechanismLeadsToWhatItShows`; `ui/paint`: `TestEveryStillIsDrawnAndNamed`, `TestNamesKeepClear`; `tests/fit`: `TestEveryMechanismFits` |
| FR-032 | `application`: `TestInkAndAirHaveTheirWord`, `TestThePistonFillerDrawsInkIn`, `TestTheStagesGoRound`; `domain/mechanisms`: `TestTheList`; `infrastructure/packed`: `TestTheDrawings`, `TestThePistonGoesUpAsTheInkComesIn`; `ui/app`: `TestTheStagesOneTapApart`; `ui/paint`: `TestInkAndAirHaveTheirGrain`; `tests/fit`: `TestEveryMechanismFits` |
| FR-033 | `application`: `TestAStillHasNoStages`, `TestWhereAPrincipleLeads`; `domain/mechanisms`: `TestTheList`; `infrastructure/packed`: `TestAStillThatIsNotListedIsLeftOut`, `TestTheDrawings`; `ui/app`: `TestAStillHasNoArrows`; `ui/paint`: `TestEveryStillIsDrawnAndNamed`, `TestTheArrowsOfAPage`; `tests/fit`: `TestEveryMechanismFits`, `TestMechanismsFitWithSomeLeftOut` |
| FR-034 | `application`: `TestWhatADrawingIs`; `tests/fit`: `TestEveryMechanismFits` |
| FR-035 | `application`: `TestTheTabletsPens`; `ui/paint`: `TestNoNameSpeaksOfTheTablet`; `tests/fit`: `TestEveryMechanismFits` |
| FR-040 | `application`: `TestTheArrowsOfAMoment`, `TestTheMomentsInTheirOrder`; `infrastructure/packed`: `TestTheMoments`, `TestWhatIsBuiltIn`; `ui/app`: `TestTheTimelineOpens`; `tests/fit`: `TestTheTimelineFits` |
| FR-041 | `application`: `TestALineOfTimeChosen`; `ui/app`: `TestTheDatesStayWhenTheLinesChange`, `TestTheTimelineOpens`; `tests/fit`: `TestTheTimelineFits` |
| FR-042 | `application`: `TestOneMoment`, `TestTheWaysFromOneToAnother`; `domain/moments`: `TestTheLine`; `infrastructure/packed`: `TestWhateverHasAPageIsToldOf`; `ui/app`: `TestAMomentLeadsOn`; `tests/fit`: `TestEveryMomentFits` |
| FR-043 | `application`: `TestTwoSourcesGiveTwoDates`; `infrastructure/packed`: `TestTheMoments`; `ui/app`: `TestAMomentLeadsOn`; `tests/fit`: `TestEveryMomentFits` |
| FR-044 | `application`: `TestAPatentHasTwoDays`; `infrastructure/packed`: `TestTheMakers`, `TestTheMoments`; `tests/fit`: `TestEveryMomentFits` |
| FR-050 | `application`: `TestTheMakers`; `domain/makers`: `TestTheyAreFound`; `infrastructure/packed`: `TestTheMakers`, `TestWhatIsBuiltIn`, `TestWhateverHasAPageIsToldOf`; `ui/app`: `TestAMakerLeadsOn`; `tests/fit`: `TestMakersFits` |
| FR-051 | `application`: `TestAMakerOfManyObjects`, `TestAMakersPage`, `TestEveryMakersPage`, `TestTheWaysFromOneToAnother`; `domain/collection`: `TestWhatBelongsTogether`; `infrastructure/packed`: `TestTheObjectsAreClean`; `ui/app`: `TestAMakerLeadsOn`; `tests/fit`: `TestMakerFits` |
| FR-052 | `application`: `TestTheMakers`; `infrastructure/packed`: `TestTheMakers`; `infrastructure/sources`: `TestTheWordsAreClean`; `tests/fit`: `TestMakerFits` |
| FR-053 | `application`: `TestEveryMakersPage`; `domain/makers`: `TestTheyAreFound`; `tests/fit`: `TestMakerFits` |
| FR-054 | `application`: `TestAFirmIsToldOfByOthers`; `tests/fit`: `TestMakerFits` |
| FR-055 | `application`: `TestTheInksListed`, `TestTheWaysFromOneToAnother`; `domain/matter`: `TestTheyAreFound`; `infrastructure/packed`: `TestWhatIsBuiltIn`, `TestWhateverHasAPageIsToldOf`; `ui/app`: `TestTheInksOpen`; `tests/fit`: `TestTheInksFit` |
| FR-056 | `application`: `TestAnInkLeadsOn`, `TestOneInk`, `TestTheWordsOfAnInk`; `infrastructure/packed`: `TestAFigureIsNeverAlone`; `ui/app`: `TestTheInksOpen`; `tests/fit`: `TestTheInksFit` |
| FR-057 | `infrastructure/packed`: `TestWhatIsNotHeldAndWhereSourcesDiffer`; `tests/fit`: `TestTheInksFit` |
| FR-058 | `application`: `TestSourcesThatDifferAboutAnInk`; `infrastructure/packed`: `TestWhatIsNotHeldAndWhereSourcesDiffer`; `tests/fit`: `TestTheInksFit` |
| FR-059 | `tests/fit`: `TestTheInksFit` |
| FR-060 | `application`: `TestTheSurfacesListed`, `TestTheWaysFromOneToAnother`; `domain/matter`: `TestTheyAreFound`; `infrastructure/packed`: `TestWhatIsBuiltIn`, `TestWhateverHasAPageIsToldOf`; `ui/app`: `TestTheSurfacesOpen`; `tests/fit`: `TestTheSurfacesFit` |
| FR-061 | `application`: `TestASurfaceLeadsOn`, `TestOneSurface`; `ui/app`: `TestTheSurfacesOpen`, `TestWhatWroteOnASurfaceOpens`; `tests/fit`: `TestTheSurfacesFit` |
| FR-062 | `application`: `TestTheInksListed`, `TestTheSurfacesListed`; `tests/fit`: `TestTheSurfacesFit` |
| FR-063 | `application`: `TestTheScience`; `domain/science`: `TestTheyAreFound`; `infrastructure/packed`: `TestWhatIsBuiltIn`, `TestWhateverHasAPageIsToldOf`; `ui/app`: `TestScienceOpens`; `ui/layout`: `TestThePrinciplesAreThoseOfTheDrawing`; `tests/fit`: `TestScienceFits` |
| FR-064 | `application`: `TestAPrinciple`, `TestHowHighALiquidClimbs`, `TestTheWaysFromOneToAnother`, `TestWhereAPrincipleLeads`; `domain/science`: `TestTheyAreFound`; `ui/app`: `TestAPrincipleLeadsToItsExperiment`, `TestAPrincipleOpens`; `tests/fit`: `TestEveryPrincipleFits` |
| FR-065 | `application`: `TestTheLeads`; `domain/science`: `TestLeads`; `infrastructure/packed`: `TestTheLeads`; `ui/app`: `TestTheLeadsOpen`; `tests/fit`: `TestTheLeadsFit` |
| FR-070 | `application`: `TestTheExperiments`; `ui/app`: `TestTheExperiments`; `ui/layout`: `TestTheExperimentsKeepTheirPlaces`; `tests/fit`: `TestLaboratoryFits` |
| FR-071 | `application`: `TestResetIsOfOneExperiment`, `TestTheSettings`; `domain/laboratory`: `TestTheFirstSettings`; `ui/app`: `TestTheExperiments`; `ui/layout`: `TestTheExperimentsKeepTheirPlaces`; `tests/fit`: `TestEveryStepFits` |
| FR-072 | `application`: `TestAKeptExperiment`, `TestTheSettings`; `domain/laboratory`: `TestADialStops`; `tests/fit`: `TestEveryLimitFits`, `TestEveryStepFits` |
| FR-073 | `application`: `TestHowHighItStands`; `domain/laboratory`: `TestCapillaryRise`, `TestTheFirstSettings` |
| FR-074 | `application`: `TestNeitherDrawnInNorPushedOut`; `domain/laboratory`: `TestCapillaryRise`, `TestUprightIsNothing` |
| FR-075 | `application`: `TestATubeThatIsTooWide`; `domain/laboratory`: `TestATubeTooWide` |
| FR-076 | `application`: `TestWhatAChannelLetsThrough`; `domain/laboratory`: `TestFlow`, `TestTheFirstSettings` |
| FR-077 | `application`: `TestAFlowThatIsRough`; `domain/laboratory`: `TestAFlowThatIsNotSmooth` |
| FR-078 | `application`: `TestHowFarAStripBends`; `domain/laboratory`: `TestBending`, `TestTheFirstSettings` |
| FR-079 | `application`: `TestAStripThatBendsFar`; `domain/laboratory`: `TestABendTooLarge` |
| FR-080 | `application`: `TestWhatAnExperimentDoesNotTell` |
| FR-090 | `application`: `TestAPenIsKept`, `TestAKindOfOnesOwn`, `TestWhatAThingIsCalled`; `domain/desk`: `TestAThingThatCouldHaveBeenEntered`; `infrastructure/mydesk`: `TestWhatIsKeptIsThereAfterARestart`; `ui/app`: `TestAPenIsAdded`, `TestAKindIsChosen`; `ui/layout`: `TestThePartsOfTheDeskStayApart`; `tests/fit`: `TestTheDeskFits`, `TestTheKindsFit` |
| FR-091 | `application`: `TestASession`; `domain/desk`: `TestWhatIsSaidOfASession`, `TestTheSessionsWithAThing`; `infrastructure/mydesk`: `TestWhatIsKeptIsThereAfterARestart`; `ui/app`: `TestASessionIsWritten`; `tests/fit`: `TestTheDeskFits` |
| FR-092 | `cmd/screenshot`: `TestTheScreensMatchTheirGoldens` |
| FR-093 | `application`: `TestDeletingAThing`, `TestDeletingASession`; `domain/desk`: `TestWhatIsLeftOfAThing`; `ui/app`: `TestAPenIsDeleted` |
| FR-094 | `application`: `TestWhatCannotBeSaved`, `TestWhatCannotBeRead`; `infrastructure/mydesk`: `TestWhatCannotBeWritten`, `TestADamagedFileIsSetAside`; `ui/app`: `TestAPenThatCannotBeSaved`, `TestASampleThatCannotBeSavedStays` |
| FR-095 | `application`: `TestInkSoaks`; `domain/laboratory`: `TestSoaking`, `TestTheFirstSettingsOfThePaper` |
| FR-096 | `application`: `TestInkThatIsNotDrawnIn`; `domain/laboratory`: `TestNotDrawnIn` |
| FR-097 | `application`: `TestAPointPresses`; `domain/laboratory`: `TestPressing`, `TestTheFirstSettingsOfThePaper` |
| FR-098 | `application`: `TestTheDepthOfColour`, `TestTheEndsOfTheColour`; `domain/laboratory`: `TestADye` |
| FR-099 | `application`: `TestTheAgedPaper`; `domain/laboratory`: `TestThePapersThatAged`; `tests/fit`: `TestAgedPaperFits` |
| FR-100 | `application`: `TestATrace`, `TestOnePointAlone`; `domain/trace`: `TestThePressure`, `TestWhatIsTold`, `TestWhereAndWhen`; `tests/fit`: `TestTheTraceFits`; `ui/app`: `TestATraceIsMeasured` |
| FR-101 | `application`: `TestKeepingATrace`, `TestLeavingTheTrace`; `domain/trace`: `TestWhereAndWhen`; `infrastructure/mydesk`: `TestATraceIsKept`; `tests/fit`: `TestTheTraceFits`; `ui/app`: `TestATraceIsGone`, `TestATraceIsMeasured` |
| FR-102 | `application`: `TestTappingWhereTheyWereMade`, `TestTheWayBackToTheMaps`, `TestWhatIsNotOnTheMap`, `TestWhatStandsBehindTheMaps`, `TestWhereTheyWereMade`; `domain/collection`: `TestWhereItWasMade`; `tests/fit`: `TestWhereTheyWereMadeFits`; `ui/app`: `TestAnObjectLeadsBackToTheMaps`, `TestWhereOpens` |
| FR-103 | `application`: `TestTheLookupOpens`; `ui/app`: `TestTheLookupIsUsed`, `TestTheWaysIntoTheLookup` |
| FR-104 | `application`: `TestTheLookupOpens`, `TestWhatACardSays`; `infrastructure/packed`: `TestTheMakersToLookUp`, `TestAMakerThatCannotBeFoundIsRefused`; `tests/fit`: `TestLookupFits` |
| FR-105 | `infrastructure/packed`: `TestTheMakersToLookUp` |
| FR-106 | `ui/app`: `TestTheLookupIsUsed`; `tests/fit`: `TestTheLettersOfTheLookup` |
| FR-107 | `tests/fit`: `TestTheLettersOfTheLookup` |
| FR-108 | `application`: `TestACountryNarrowsTheLookup`, `TestWhatACardSays`; `infrastructure/packed`: `TestTheMakersToLookUp`; `ui/app`: `TestTheLookupIsUsed` |
| FR-109 | `application`: `TestACountryNarrowsTheLookup`, `TestAKeptLookup`; `tests/fit`: `TestLookupFits` |
| FR-110 | `application`: `TestTheLookedUp`, `TestEveryLookedUp`; `ui/app`: `TestTheWaysIntoTheLookup`; `tests/fit`: `TestLookedFits` |
| FR-111 | `application`: `TestTheLookedUp`, `TestTheNearest`; `tests/fit`: `TestLookedFits` |
| FR-112 | `application`: `TestTheLookedUp`, `TestEveryLookedUp`; `infrastructure/packed`: `TestTheMakersToLookUp` |
| FR-113 | `application`: `TestTheWayBackToTheLookup`; `ui/app`: `TestTheLookupIsUsed` |
| FR-114 | `application`: `TestEveryMakerIsFound` |
| FR-115 | `infrastructure/packed`: `TestTheMakersToLookUp` |
| NFR-SPEED-001 | `tests/speed`, run on the tablet |
| NFR-START-001 | by hand on the tablet |
| NFR-ACCURATE-001 | `infrastructure/packed`: `TestAFigureIsNeverAlone`; `cmd/packscribarium` against the sources themselves |
| NFR-ACCURATE-002 | `domain/laboratory`: every test |
| NFR-DIGITS-001 | `application`: `TestFiveDigitsAtMost` |
| NFR-GEOMETRY-001 | `tests/fit`: `TestAPartInAnotherIsFound`, `TestNoPartLiesOverAnother` |
| NFR-COLOUR-001 | `ui/theme`: `TestOnlyPureHuesAndGreys` |
| NFR-COLOUR-002 | `ui/theme`: `TestWordsReadOnTheirColour` |
| NFR-COLOUR-003 | the `qtfb` tests, in reMarkablePro-common |
| NFR-COLOUR-004 | `cmd/screenshot`: `TestTheScreensMatchTheirGoldens`; `cmd/screenshot`: `TestTheScreensMatchTheirGoldens` |
| NFR-LEGIBLE-001 | the golden images |
| NFR-NET-001 | the `ui/atlas/loop` tests, in reMarkablePro-common |
| NFR-AWAKE-001 | the `awake` tests, in reMarkablePro-common |
| NFR-DATA-001 | the `statefile` and `notebooks` tests, in reMarkablePro-common |
| NFR-PRIV-001 | `.`: `TestTheAppNamesItselfAndItsPage` |
| NFR-LOG-001 | the `runtimelog` tests, in reMarkablePro-common |

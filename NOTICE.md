# What each licence covers

Scribarium's own code is © Oliver Ernster, under the GNU General Public License,
version 3: see [LICENSE](LICENSE). The data, words and photographs built into it are
separate works by other people. They keep their own terms; the GPL does not replace them.
None of their authors endorses Scribarium.

The files are in `internal/infrastructure/packed/data`.

## Kinds, mechanisms, moments, makers, inks, surfaces and principles

`families.json`, `kinds.json`, `mechanisms.json`, `moments.json`, `makers.json`, `makers-more.json`, `inks.json`,
`surfaces.json` and `principles.json` hold whole sentences of Wikipedia's articles, under
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/).

- **By:** Wikipedia's contributors. The files name each article with the number of the
  revision used; the article's history names who wrote it.
- **Changed here:** marks of reference are left out. Nothing else within a sentence is changed.

You may use these files under CC BY-SA 4.0 alone, without the GPL, except for the parts named
below, which keep their own terms.

- **National Bureau of Standards:** sentences and figures of its Circulars C426 and C447 and its
  Research Paper 779. Republished courtesy of the National Institute of Standards and
  Technology.
- **Patents of the United States:** sentences of patents that are out of force and out of copyright.
- **Encyclopaedia Britannica, 1911:** out of copyright.
- **Wikidata:** years, countries, seats and founders in `makers-more.json`, under
  [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/).

The app names the source beside what it gave.

## Measured values

`values.json` holds figures as their sources print them, each with its source and that source's
terms: the National Bureau of Standards as above; papers under
[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), among them the preprint
[10.21203/rs.3.rs-10448967](https://doi.org/10.21203/rs.3.rs-10448967) on the hardness of pencil
leads; Wikipedia, as above; the International Association for the Properties of Water and Steam,
whom the app names beside its figures as it asks.

## Objects

`objects.json` holds the records of museums and what each says of its objects. The licence of each
record and of its words stands beside it: [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/)
or the public domain for most; CC BY or CC BY-SA for some. The words of an object from Wikimedia
Commons are its uploader's, whom the app names.

- **Changed here:** marks for slanted letters are left out, as are sentences that tell nothing of
  the object. Loose spaces are closed. Nothing else within a sentence is changed.
- **Countries:** the country an object was made in is given here where its record names one alone.
  It is the country as it is today.

## The map

The outlines of countries are from [Natural Earth](https://www.naturalearthdata.com), in the public
domain. They are changed in one way: Crimea is drawn as part of Ukraine.

## Laboratory

The formulas are those of Wikipedia's articles Jurin's law, Capillary length, Hagen-Poiseuille
equation, Reynolds number, Deflection (engineering), Second moment of area, Euler-Bernoulli beam
theory, Washburn's equation, Pressure, Friction, Beer-Lambert law, Transmittance and Speed. How much
of their folding strength seven papers kept is table 3 of Research Paper 779, named above.

## Drawings of mechanisms

The files of `geometry` are drawn for Scribarium. They explain; they are not to scale and are not of
any one maker's pen.

## Photographs

The folder `photographs` holds pictures from those collections, each under its own licence: CC0,
CC BY, CC BY-SA or the public domain. None forbids commercial use or changes.

- **By:** [SOURCES.md](SOURCES.md) names each picture's maker, page and licence; the app
  shows the maker and the licence with the picture.
- **Changed here:** each is made smaller; one marked "cropped" there shows a part of the picture.

You may use each under its own licence alone, without the GPL.

Scribarium is not connected with any of these bodies, nor with any maker of pens; it uses no emblem
of theirs.

## Articles

Those a reader opens are Wikipedia's, under CC BY-SA 4.0; each picture has its own
licence, shown with the article. They are fetched, not built in.

## Libraries and fonts

`golang.org/x` libraries are under the BSD 3-Clause licence. The DejaVu fonts are
under [their own](https://github.com/oernster/reMarkablePro-common/blob/main/ui/canvas/fonts/LICENSE-DejaVu.txt),
kept beside them in reMarkablePro-common. A built copy given to anybody else must
have both licences with it.

## Additional permission

Under section 7 of the GNU General Public License, version 3, I give this
additional permission for my own code here and in reMarkablePro-common:

> You may combine this program with the material listed above and convey the
> result, with that material under its own licence rather than under the GPL.
> The GPL still governs the program's own code.

You may leave this permission out of your own copy, as that section says.

package application

import (
	"slices"
	"strings"

	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"
)

const (
	// readOnTheDay is said of what a subject shows in About these figures.
	readOnTheDay = "Everything was read on 26 December 2026."
	// openLicence is what a patent out of force is.
	openLicence = "Public domain"
	// partOfName parts whose a page is from what it is called, in the name of a source.
	partOfName = ": "
	// The Bureau's words are republished by courtesy, which a credit says in short.
	courtesy      = "Republished courtesy of the National Institute of Standards and Technology"
	courtesyShort = "republished courtesy of NIST"
)

// credited is somebody whose words or figures a page shows.
type credited struct {
	whose, licence  string
	words, measured bool
}

// crediting gathers the credit of a page: whose its words, its figures and its picture are, each
// once.
type crediting struct {
	of   []credited
	more []string
}

func (c *crediting) from(s cited.Source) *credited {
	whose, _, _ := strings.Cut(s.Name, partOfName)
	i := slices.IndexFunc(c.of, func(o credited) bool { return o.whose == whose })
	if i < 0 {
		i, c.of = len(c.of), append(c.of, credited{whose: whose, licence: s.Licence})
	}
	return &c.of[i]
}

func (c *crediting) words(of ...cited.Words) *crediting {
	for _, w := range of {
		c.from(w.From).words = true
	}
	return c
}

func (c *crediting) figures(of ...cited.Source) *crediting {
	for _, s := range of {
		c.from(s).measured = true
	}
	return c
}

// said adds a sentence, without its full stop.
func (c *crediting) said(words string) *crediting {
	c.more = append(c.more, words)
	return c
}

// picture adds who made a picture, which what is; nothing where there is none.
func (c *crediting) picture(what string, p *cited.Picture) *crediting {
	if p == nil {
		return c
	}
	by := *p
	if by.Maker == NotKnown {
		by.Maker = "maker " + NotKnown
	}
	return c.said(strings.TrimSuffix(credits.Picture(what, &by), "."))
}

// line is the credit: those of words, those of both, those of figures, then the rest.
func (c *crediting) line() string {
	var said []string
	for _, use := range []struct {
		what            string
		words, measured bool
	}{{"Words", true, false}, {"Words and figures", true, true}, {"Figures", false, true}} {
		var by []string
		for _, o := range c.of {
			if o.words != use.words || o.measured != use.measured {
				continue
			}
			by = append(by, o.whose+", "+strings.Replace(o.licence, courtesy, courtesyShort, 1))
		}
		if len(by) > 0 {
			said = append(said, use.what+": "+strings.Join(by, "; "))
		}
	}
	line := strings.Join(append(said, c.more...), ". ") + "."
	return strings.ReplaceAll(line, openLicence, strings.ToLower(openLicence))
}

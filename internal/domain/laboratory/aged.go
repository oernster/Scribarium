package laboratory

// AgedInks is how many inks were on the papers that were aged; a bare one stands before them.
const AgedInks = 3

// AgedPaper is one that was aged for 72 hours at 100 degrees: what it is made of, its size and how
// much of its folding strength it kept, in percent, bare and then under each ink.
type AgedPaper struct {
	Fibre, Size string
	Kept        [1 + AgedInks]int
}

// AgedPapers are the seven of table 3 of research paper 779 of the National Bureau of Standards
// (1935), as printed (FR-099). The 0 of the fourth was measured.
func AgedPapers() []AgedPaper {
	return []AgedPaper{
		{"All purified wood fibre", "rosin and glue", [...]int{83, 51, 41, 62}},
		{"60% rag, 40% bleached sulphite", "rosin", [...]int{63, 43, 45, 50}},
		{"60% rag, 40% bleached sulphite", "rosin and glue", [...]int{42, 24, 23, 27}},
		{"All bleached sulphite", "rosin", [...]int{42, 0, 16, 17}},
		{"Half bleached, half unbleached sulphite", "rosin", [...]int{23, 8, 9, 8}},
		{"All purified wood fibre", "rosin and starch", [...]int{98, 48, 55, 74}},
		{"All rag", "rosin and glue", [...]int{72, 50, 54, 52}},
	}
}

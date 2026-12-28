package application

import (
	"strings"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/text"

	"scribarium/internal/domain/science"
)

// tellings are the words of a thing with one sentence, with two and so on, for a page to show as
// many as it has room for: the first of each source before any second one. Those of one source stay
// together in their order.
func tellings(of []cited.Words) (out []string) {
	taken, all := make([]int, len(of)), 0
	for _, w := range of {
		all += len(w.Sentences)
	}
	take := func(i int) {
		taken[i]++
		var said []string
		for j, w := range of {
			said = append(said, w.Sentences[:taken[j]]...)
		}
		out = append(out, strings.Join(said, " "))
	}
	for i, w := range of {
		if len(w.Sentences) > 0 {
			take(i)
		}
	}
	for i, w := range of {
		for taken[i] < len(w.Sentences) {
			take(i)
		}
	}
	return out
}

// MeasuredRow is a figure that was measured, never apart from how: Of is what it was measured of,
// empty where Name says so; Under has what it is compared with and what it was measured at.
type MeasuredRow struct{ Name, Of, Value, Under string }

// noWarmth is said where a source gives no temperature (FR-056).
const noWarmth = "temperature " + NotKnown

// asDrawn are the names of figures in the words of a page of their own, by the ID of the value.
var asDrawn = map[string]string{
	"flow-time-writing-ink-time-for-an-80-ml-pipette-to-empty-1": "A pipette of 80 ml runs empty in",
	"ageing-7-ink-1": "Folding strength inked rag paper kept",
}

// parted is what a value is of, apart from how that was treated: "rag paper", "with ink 1".
func parted(of string) (thing, how string) {
	for _, treated := range []string{", with ", ", without "} {
		if i := strings.LastIndex(of, treated); i >= 0 {
			return of[:i], strings.TrimPrefix(of[i:], ", ")
		}
	}
	return of, ""
}

// together says whether two values are for one row: the same quantity from one source under the
// same conditions, of one thing treated in two ways or of two things.
func together(a, b *science.Value) bool {
	thing, how := parted(a.Of)
	other, way := parted(b.Of)
	return a.Quantity == b.Quantity && a.From.Name == b.From.Name && a.Given == b.Given && (how != "" && way != "" && thing == other || how == "" && way == "" && thing != other)
}

// withUnit is a value as it is written.
func withUnit(v *science.Value) string {
	const percent = "%"
	said := v.Value
	if v.Spread != "" {
		said += " " + v.Spread
	}
	if v.Unit == percent {
		return said + percent
	}
	return strings.TrimSpace(said + " " + v.Unit)
}

// measuredRows are some figures by their IDs, those that are compared in one row.
func (d *Desk) measuredRows(ids []string) (rows []MeasuredRow, from []cited.Source) {
	var first *science.Value
	var with []string
	end := func() {
		if first != nil {
			rows = append(rows, measuredRow(first, with))
		}
	}
	for _, id := range ids {
		v := d.Science.Values.One(id)
		from = append(from, v.From)
		if first != nil && together(first, v) {
			thing, how := parted(v.Of)
			with = append(with, or(how, thing)+": "+withUnit(v))
			continue
		}
		end()
		first, with = v, nil
	}
	end()
	return rows, from
}

func measuredRow(v *science.Value, with []string) MeasuredRow {
	const open, shut = "(", ")"
	thing, how := parted(v.Of)
	row := MeasuredRow{Name: asDrawn[v.ID], Value: withUnit(v)}
	if row.Name == "" {
		row.Name, row.Of = strings.TrimSpace(text.Capital(v.Quantity)+" "+how), thing
	}
	if _, method, ok := strings.Cut(v.Method, open); ok {
		with = append(with, strings.TrimSuffix(method, shut))
	}
	if v.Given != "" {
		with = append(with, v.Given)
	}
	if !v.Warm {
		with = append(with, noWarmth)
	}
	row.Under = strings.Join(with, "; ")
	return row
}

package mydesk

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/ink"
	commonkit "remarkablepro-common/testkit"

	"scribarium/internal/domain/desk"
)

var day = dates.Date{Year: 2026, Month: time.May, Day: 12}

var byHand = ink.Words{Strokes: []ink.Stroke{ink.Drawn(ink.Ballpoint, ink.Black, []ink.Point{{X: 1, Y: 2, W: 3}, {X: 4, Y: 5, W: 3}})}}

// FR-090, FR-091: what is kept is there after a restart, words written by hand included; a number
// stands for one entry alone, one that was deleted too.
func TestWhatIsKeptIsThereAfterARestart(t *testing.T) {
	t.Parallel()
	at := t.TempDir()
	own := In(at, &commonkit.Log{})
	if all, err := own.Things.Read(); len(all) != 0 || err != nil || own.Things.Highest() != 0 {
		t.Fatalf("a new desk holds %v, %v", all, err)
	}
	things := []desk.Thing{
		{N: 4, Name: byHand, Tip: ink.Words{Typed: "steel, medium"}, Kind: desk.Kind{ID: "fountain-pen", Name: "Fountain pen"}, Since: day},
		{N: 2, Sort: desk.Paper, Kind: desk.Kind{Own: byHand}, Since: day, Gone: true},
	}
	sessions := []desk.Session{{N: 1, Used: [desk.Sorts]int{4, 0, 2}, Date: day, Said: [desk.Qualities]int{2, 0, 3, 5}}}
	if err := errors.Join(own.Things.Write(things), own.Sessions.Write(sessions), own.Things.Write(things[1:]), own.Things.Write(things)); err != nil {
		t.Fatal(err)
	}
	own = In(at, &commonkit.Log{})
	if got, err := own.Things.Read(); err != nil || !reflect.DeepEqual(got, things) {
		t.Errorf("the things are %+v, %v", got, err)
	}
	if got, err := own.Sessions.Read(); err != nil || !reflect.DeepEqual(got, sessions) {
		t.Errorf("the sessions are %+v, %v", got, err)
	}
	if err := own.Things.Write(things[1:]); err != nil {
		t.Fatal(err)
	}
	own = In(at, &commonkit.Log{})
	if _, err := own.Things.Read(); err != nil || own.Things.Highest() != 4 {
		t.Errorf("the highest number is %d, %v", own.Things.Highest(), err)
	}
}

// A file that holds what could not have been entered is moved aside, never written over.
func TestADamagedFileIsSetAside(t *testing.T) {
	t.Parallel()
	const since = `"Since":{"Year":2026,"Month":5,"Day":12}`
	for what, state := range map[string]string{
		"no number":         `{"Highest":3,"Entries":[{"N":0,` + since + `}]}`,
		"a number twice":    `{"Highest":3,"Entries":[{"N":1,` + since + `},{"N":1,` + since + `}]}`,
		"above the highest": `{"Highest":3,"Entries":[{"N":4,` + since + `}]}`,
		"no list":           `{"Entries":7}`,
	} {
		at := t.TempDir()
		path := filepath.Join(at, thingsFile)
		raw := `{"Format":1,"State":` + state + `}`
		if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := In(at, &commonkit.Log{}).Things.Read(); err == nil || what != "no list" && !errors.Is(err, ErrDamaged) {
			t.Errorf("%s: %v", what, err)
		}
		names, _ := os.ReadDir(at)
		if len(names) != 1 || !strings.HasPrefix(names[0].Name(), thingsFile) || names[0].Name() == thingsFile {
			t.Errorf("%s: the folder holds %v", what, names)
		}
	}
}

// FR-094: a folder that cannot be written answers an error and changes no number.
func TestWhatCannotBeWritten(t *testing.T) {
	t.Parallel()
	at := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(at, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	own := In(at, &commonkit.Log{})
	if err := own.Things.Write([]desk.Thing{{N: 9, Since: day}}); err == nil || own.Things.Highest() != 0 {
		t.Errorf("written as %d, %v", own.Things.Highest(), err)
	}
}

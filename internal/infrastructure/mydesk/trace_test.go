package mydesk

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	commonkit "remarkablepro-common/testkit"

	"scribarium/internal/domain/trace"
)

// FR-101: the trace kept is there after a restart, none is once it is deleted.
func TestATraceIsKept(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	in := func() (trace.Trace, error) { return In(folder, &commonkit.Log{}).Trace.Read() }
	if of, err := in(); len(of) != 0 || err != nil {
		t.Errorf("at first %v, %v", of, err)
	}
	want := trace.Trace{{{When: 0, X: 1.25, Y: 2.5, Count: 7}, {When: time.Millisecond, X: 3, Y: 4, Count: trace.MostCount}}}
	if err := In(folder, &commonkit.Log{}).Trace.Write(want); err != nil {
		t.Fatal(err)
	}
	if of, err := in(); !reflect.DeepEqual(of, want) || err != nil {
		t.Errorf("%v, %v, not %v", of, err, want)
	}
	if err := In(folder, &commonkit.Log{}).Trace.Write(nil); err != nil {
		t.Fatal(err)
	}
	if of, err := in(); len(of) != 0 || err != nil {
		t.Errorf("once deleted %v, %v", of, err)
	}
}

// A file with what no marker could have given is moved aside, not read.
func TestADamagedTrace(t *testing.T) {
	t.Parallel()
	for what, strokes := range map[string]string{"a count above the most": `[[{"When":0,"X":1,"Y":1,"Count":4097}]]`, "no trace": `"ink"`} {
		at := t.TempDir()
		path := filepath.Join(at, traceFile)
		if err := os.WriteFile(path, []byte(`{"Format":1,"State":{"Strokes":`+strokes+`}}`), 0o600); err != nil {
			t.Fatal(err)
		}
		if of, err := In(at, &commonkit.Log{}).Trace.Read(); err == nil || len(of) != 0 {
			t.Errorf("%s: %v, %v", what, of, err)
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("%s: the file is still in its place: %v", what, err)
		}
	}
}

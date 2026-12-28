package mydesk

import (
	"encoding/json"
	"fmt"

	"remarkablepro-common/infrastructure/statefile"

	"scribarium/internal/domain/trace"
)

// The one trace of a pen that the reader asked for (FR-101).
const (
	traceFile   = "trace.json"
	traceFormat = 1
)

// traced is a trace as its file has it.
type traced struct{ Strokes trace.Trace }

// UnmarshalJSON refuses what no marker could have given, so that the file it is from is set aside.
func (t *traced) UnmarshalJSON(raw []byte) error {
	type plain traced
	if err := json.Unmarshal(raw, (*plain)(t)); err != nil {
		return err
	}
	if !t.Strokes.Holds() {
		return fmt.Errorf("%w: a trace", ErrDamaged)
	}
	return nil
}

// traces keeps it.
type traces struct{ kept statefile.File[traced] }

func (t traces) Read() (trace.Trace, error) {
	of, err := t.kept.Read()
	return of.Strokes, err
}

func (t traces) Write(of trace.Trace) error { return t.kept.Write(traced{of}) }

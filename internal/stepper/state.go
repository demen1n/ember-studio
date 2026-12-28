package stepper

import "github.com/demen1n/ember-studio/internal/query"

// Status tells where a session is.
type Status string

// Statuses.
const (
	Paused   Status = "paused"
	Finished Status = "finished"
	Failed   Status = "failed" // on an error of the server
)

// Mode is how far Run goes.
type Mode string

// Modes.
const (
	Step     Mode = "step"     // one statement, with all it calls
	Into     Mode = "into"     // into the next call of the statement
	Out      Mode = "out"      // to the caller
	Continue Mode = "continue" // to a breakpoint or the end
)

// Breakpoint is a line of a source; Unit is empty for the program itself.
type Breakpoint struct {
	Unit string `json:"unit"`
	Line int    `json:"line"`
}

// Command is what Run is to do.
type Command struct {
	Mode Mode `json:"mode"`
	// To run to the cursor, its line is one of Breakpoints.
	Breakpoints []Breakpoint `json:"breakpoints"`
	// Lasting agrees to the statement State.Lasting warns about.
	Lasting bool `json:"lasting"`
}

// Variable is a variable as the user sees it.
type Variable struct {
	Name    string `json:"name"`
	Role    string `json:"role"`
	Type    string `json:"type"`
	Value   any    `json:"value"` // a cell, see query.Cell
	Changed bool   `json:"changed"`
}

// Frame is a routine under way.
type Frame struct {
	Name string `json:"name"`
	Unit string `json:"unit"` // where its source is, see Session.Source
	// At is the statement to run next, the one that failed or that waits for
	// a call.
	At   *Place     `json:"at"`
	Vars []Variable `json:"vars"`
}

// State is what the user sees when the debugger stops.
type State struct {
	Status Status `json:"status"`
	// Frames are the routines under way: the current one, then its callers.
	Frames []Frame `json:"frames"`
	// Returned is the value of a function that has just ended: the statement
	// that called it is still to finish.
	Returned *Variable `json:"returned"`
	// Note tells why Into has not gone into a call.
	Note string `json:"note"`
	// Rows are those of SUSPEND since the last answer, Suspended counts all.
	Rows      [][]any `json:"rows"`
	Suspended int     `json:"suspended"`
	Error     string  `json:"error"` // of the server
	// Handled tells that a WHEN around might have caught the error.
	Handled bool `json:"handled"`
	// Refusal tells why the debugger cannot run the statement At.
	Refusal string `json:"refusal"`
	// Lasting warns that a rollback will not undo the statement At.
	Lasting     string `json:"lasting"`
	Interrupted bool   `json:"interrupted"` // by Cancel
	// Late tells that a loop has too many rows to read them all beforehand:
	// it may see what its body changes, though on the server it does not.
	Late bool `json:"late"`
}

func (f *frame) shown() Frame {
	out := Frame{Name: f.name, Unit: f.unit.id, Vars: make([]Variable, 0, len(f.vars))}
	if f.cur != nil {
		out.At = place(f.src, f.head(f.cur))
	}
	for _, v := range f.vars {
		out.Vars = append(out.Vars, v.shown())
	}
	return out
}

func (v *variable) shown() Variable {
	return Variable{Name: v.name, Role: v.role, Type: v.typ, Value: query.Cell(v.value, v.dbType), Changed: v.changed}
}

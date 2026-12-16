package diag

import (
	"fmt"
	"runtime/debug"
)

// PanicError is a panic turned into an error. Its text leaves the panic
// value out: the value may quote data from a database.
type PanicError struct {
	Kind  string // Go type of the panic value
	Stack string
}

func (e *PanicError) Error() string {
	return "внутренняя ошибка (" + e.Kind + "), подробности в логе"
}

// Recover turns a panic into a *PanicError in *err; defer it. A panic in a
// goroutine of its own would otherwise end the process.
func Recover(err *error) {
	if v := recover(); v != nil {
		// Before the deferred call returns, the stack still has the frames
		// that panicked.
		*err = &PanicError{Kind: fmt.Sprintf("%T", v), Stack: string(debug.Stack())}
	}
}

package stepper

import (
	"context"

	"github.com/demen1n/ember-studio/internal/fb"
)

// The server keeps a FOR apart from what its body changes: it does not see
// the rows the body adds. A cursor beside the statements of the body does,
// and may never end. So the rows are read before the body runs, up to these
// limits; past them the next ones are read on the way.
//
// A SUSPEND in the body ends that protection on the server too: such a loop
// is live, its rows are read one by one.
const (
	aheadRows  = 100_000
	aheadBytes = 64 << 20
	valueBytes = 16 // of a value besides its text
)

// ahead holds the rows of a FOR.
type ahead struct {
	rs    rows
	types []string
	live  bool
	buf   [][]any
	i     int
	ended bool
	// err is what the server failed with after the rows in buf.
	err error
	// late tells that not all rows were read before the body.
	late bool
}

// start reads the first rows. It fails only when it was canceled: other
// errors come in their turn, after the rows before them.
func (a *ahead) start(ctx context.Context) error {
	a.fill(ctx)
	if a.err != nil && fb.Canceled(a.err) {
		return a.err
	}
	a.late = !a.ended && !a.live
	return nil
}

func (a *ahead) fill(ctx context.Context) {
	a.buf, a.i = a.buf[:0], 0
	for size := 0; len(a.buf) < aheadRows && size < aheadBytes; {
		row, err := a.read(ctx)
		if err != nil || row == nil {
			a.err, a.ended = err, true
			a.rs.close()
			return
		}
		a.buf = append(a.buf, row)
		if a.live {
			return
		}
		size += rowBytes(row)
	}
}

// read returns the next row that is not a filler.
func (a *ahead) read(ctx context.Context) ([]any, error) {
	for {
		row, err := a.rs.next(ctx)
		if err != nil || row == nil || !a.live || row[len(row)-1] == nil {
			return row, err
		}
	}
}

func rowBytes(row []any) int {
	n := 0
	for _, v := range row {
		n += valueBytes
		switch v := v.(type) {
		case string:
			n += len(v)
		case []byte:
			n += len(v)
		}
	}
	return n
}

func (a *ahead) next(ctx context.Context) ([]any, error) {
	if a.i == len(a.buf) && !a.ended {
		a.fill(ctx)
		if a.err != nil && fb.Canceled(a.err) {
			a.err = errLostLoop
		}
	}
	if a.i < len(a.buf) {
		a.i++
		return a.buf[a.i-1], nil
	}
	return nil, a.err
}

func (a *ahead) close() {
	if !a.ended {
		a.ended = true
		a.rs.close()
	}
}

package script

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/demen1n/ember-studio/internal/diag"
)

// ddlHint explains the usual failure of DML after DDL in one transaction:
// Firebird shows new objects to DML only after a commit.
const ddlHint = "в транзакции есть незакоммиченный DDL: созданные объекты станут доступны после COMMIT " +
	"(добавьте COMMIT после DDL или SET AUTODDL ON в начале скрипта)"

// Tx is the part of *sql.Tx the runner uses.
type Tx interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	Commit() error
	Rollback() error
}

// Beginner starts the transactions of a script.
type Beginner interface {
	BeginTx(ctx context.Context) (Tx, error)
}

// Status is the state of an item.
type Status string

// Item states.
const (
	Pending    Status = "pending"
	OK         Status = "ok"
	Failed     Status = "error"
	Skipped    Status = "skipped"     // not run: ignored, or the script stopped before it
	RolledBack Status = "rolled-back" // ran, but its transaction was rolled back
	Unknown    Status = "unknown"     // ran, but the connection was lost during its COMMIT
)

// Event reports the new state of an item.
type Event struct {
	Index    int
	Status   Status
	Elapsed  time.Duration
	Affected int64
	Err      error // for Failed
	// Note is for Skipped, RolledBack and Unknown, a hint for Failed; with OK
	// it tells that a COMMIT without an answer is found saved.
	Note string
}

// Options of a run.
type Options struct {
	// ContinueOnError runs the rest of the script after a failed statement
	// and commits what succeeded. By default the script stops at the first
	// error and its transaction is rolled back.
	ContinueOnError bool
	// AutoDDL commits after each DDL statement, as isql does by default:
	// Firebird shows new objects to DML only after a commit. SET AUTODDL
	// in the script switches it.
	AutoDDL bool
	// Checker, if set, finds out how a COMMIT of DDL that got no answer
	// ended.
	Checker Checker
}

// Result sums up a run.
type Result struct {
	OK, Failed, Skipped, RolledBack, Unknown int

	Canceled bool
	// DDLCommitted is set when committed statements changed metadata, or may
	// have: see Unknown.
	DDLCommitted bool
	// Err is an error outside the statements: begin or final commit.
	Err     error
	Elapsed time.Duration
}

// Run executes the items in order. COMMIT and ROLLBACK end the script
// transaction, the next statement starts a new one; with AutoDDL (the
// option or SET AUTODDL ON) each DDL statement is committed at once. What is left uncommitted at the end is
// committed unless the script stopped on an error or was canceled.
func Run(ctx context.Context, b Beginner, items []Item, opt Options, report func(Event)) Result {
	r := &runner{ctx: ctx, b: b, items: items, opt: opt, report: report, autoDDL: opt.AutoDDL}
	start := time.Now()
	if err := guard(r.run); err != nil {
		r.res.Err = err
		_ = guard(func() { _ = r.rollback("откачен: внутренняя ошибка") }) // the first error is the cause
	}
	r.res.Elapsed = time.Since(start)
	return r.res
}

// guard runs f and returns its panic as an error.
func guard(f func()) (err error) {
	defer diag.Recover(&err)
	f()
	return nil
}

type runner struct {
	ctx    context.Context
	b      Beginner
	items  []Item
	opt    Options
	report func(Event)

	tx         Tx
	inTx       []int // items run in the open transaction
	pendingDDL bool
	autoDDL    bool
	res        Result
}

func (r *runner) run() {
	for i, it := range r.items {
		if r.canceled(i) {
			return
		}
		if !r.step(i, it) && !r.opt.ContinueOnError {
			if r.canceled(i + 1) { // that is why it failed
				return
			}
			r.stop(i+1, "не выполнен: скрипт остановлен на ошибке")
			return
		}
	}
	if r.tx == nil || r.canceled(len(r.items)) {
		return
	}
	if err := r.commit(); err != nil && !errors.Is(err, errSaved) {
		r.res.Err = err
	}
}

// canceled ends a canceled script; the items from next on have not run.
func (r *runner) canceled(next int) bool {
	if r.ctx.Err() == nil {
		return false
	}
	r.res.Canceled = true
	r.stop(next, "выполнение отменено")
	return true
}

// step runs one item and reports whether it succeeded.
func (r *runner) step(i int, it Item) bool {
	switch it.Kind {
	case SetTerm:
		r.emit(Event{Index: i, Status: OK})
	case Ignored:
		r.emit(Event{Index: i, Status: Skipped, Note: it.Note})
	case AutoDDL:
		r.autoDDL = it.On
		r.emit(Event{Index: i, Status: OK})
	case Unsupported:
		r.emit(Event{Index: i, Status: Failed, Err: errors.New(it.Note)})
		return false
	case Commit:
		return r.end(i, r.commit)
	case Rollback:
		return r.end(i, func() error { return r.rollback("откачен оператором ROLLBACK") })
	default:
		return r.exec(i, it)
	}
	return true
}

func (r *runner) exec(i int, it Item) bool {
	if r.tx == nil {
		tx, err := r.b.BeginTx(r.ctx)
		if err != nil {
			r.emit(Event{Index: i, Status: Failed, Err: err})
			return false
		}
		r.tx = tx
	}
	start := time.Now()
	res, err := r.tx.ExecContext(r.ctx, it.SQL)
	ev := Event{Index: i, Status: OK, Elapsed: time.Since(start)}
	if err != nil {
		ev.Status, ev.Err = Failed, err
		if r.pendingDDL && !it.DDL {
			ev.Note = ddlHint
		}
		r.emit(ev)
		return false
	}
	if res != nil {
		ev.Affected, _ = res.RowsAffected()
	}
	r.emit(ev)
	r.inTx = append(r.inTx, i)
	if it.DDL {
		r.pendingDDL = true
		if r.autoDDL {
			return r.autoCommit(i)
		}
	}
	return true
}

// autoCommit commits after the DDL statement i. There is no COMMIT in the
// script to carry the error: a refused one is the error of the statement; with
// an unknown outcome the statement stays Unknown and the run has the error.
func (r *runner) autoCommit(i int) bool {
	err := r.commit()
	if err == nil {
		return true
	}
	if errors.Is(err, errSaved) {
		return r.savedAt(i)
	}
	if commitUnknown(err) {
		r.res.Err = err
		return false
	}
	r.res.RolledBack-- // marked by commit, but it counts as failed
	r.emit(Event{Index: i, Status: Failed, Err: err})
	return false
}

// savedAt ends the item i, whose COMMIT is saved though it got no answer. The
// connection is gone, and with it the rest of the script.
func (r *runner) savedAt(i int) bool {
	if i == len(r.items)-1 {
		return true
	}
	r.res.Err = errSaved
	return false
}

// end runs COMMIT or ROLLBACK of the script.
func (r *runner) end(i int, f func() error) bool {
	start := time.Now()
	err := f()
	if errors.Is(err, errSaved) {
		r.emit(Event{Index: i, Status: OK, Elapsed: time.Since(start), Note: noteSaved})
		return r.savedAt(i)
	}
	if err != nil {
		r.emit(Event{Index: i, Status: Failed, Err: err, Elapsed: time.Since(start)})
		return false
	}
	r.emit(Event{Index: i, Status: OK, Elapsed: time.Since(start)})
	return true
}

func (r *runner) commit() error {
	if r.tx == nil {
		return nil
	}
	check := r.prepareCheck()
	err := r.tx.Commit()
	r.tx = nil
	if commitUnknown(err) {
		switch check() {
		case OutcomeSaved:
			r.show(OK, noteSaved)
			r.inTx, r.pendingDDL = nil, false
			r.res.DDLCommitted = true
			return errSaved
		case OutcomeNotSaved:
			r.mark(RolledBack, noteNotSaved)
			r.pendingDDL = false
			return errNotSaved
		}
		r.mark(Unknown, noteUnknown)
		r.res.DDLCommitted = r.res.DDLCommitted || r.pendingDDL
		r.pendingDDL = false
		return err
	}
	if err != nil {
		r.mark(RolledBack, "откачен: COMMIT не прошёл")
		return err
	}
	r.inTx = nil
	r.res.DDLCommitted = r.res.DDLCommitted || r.pendingDDL
	r.pendingDDL = false
	return nil
}

// prepareCheck remembers what is needed to find out how the coming COMMIT
// ends, should its answer be lost. Only DDL leaves a trace to look for.
func (r *runner) prepareCheck() func() Outcome {
	unknown := func() Outcome { return OutcomeUnknown }
	if r.opt.Checker == nil || !r.pendingDDL {
		return unknown
	}
	ran := make([]Item, len(r.inTx))
	for i, n := range r.inTx {
		ran[i] = r.items[n]
	}
	t, ok := lastTarget(ran)
	if !ok {
		return unknown
	}
	id, err := r.opt.Checker.TxID(r.ctx, r.tx)
	if err != nil {
		return unknown // the COMMIT tells what is wrong
	}
	return func() Outcome {
		r.show(Unknown, noteChecking)
		return r.opt.Checker.Outcome(r.ctx, id, t)
	}
}

// show reports a state of the statements of the transaction that is not
// counted.
func (r *runner) show(s Status, note string) {
	if r.report == nil {
		return
	}
	for _, i := range r.inTx {
		r.report(Event{Index: i, Status: s, Note: note})
	}
}

func (r *runner) rollback(note string) error {
	if r.tx == nil {
		return nil
	}
	err := r.tx.Rollback()
	if errors.Is(err, sql.ErrTxDone) {
		err = nil // a cancel has rolled it back already
	}
	r.tx = nil
	r.mark(RolledBack, note)
	r.pendingDDL = false
	return err
}

// commitUnknown reports a connection lost during a COMMIT, as fb.Commit does.
func commitUnknown(err error) bool {
	var u interface{ CommitUnknown() bool }
	return errors.As(err, &u) && u.CommitUnknown()
}

// mark re-reports the statements of a transaction that ended otherwise than
// by a commit.
func (r *runner) mark(s Status, note string) {
	for _, i := range r.inTx {
		r.emit(Event{Index: i, Status: s, Note: note})
	}
	r.inTx = nil
}

// stop rolls the open transaction back and skips the items from i on.
func (r *runner) stop(from int, note string) {
	if err := r.rollback("откачен: скрипт не завершён"); err != nil && r.res.Err == nil {
		r.res.Err = err
	}
	for i := from; i < len(r.items); i++ {
		r.emit(Event{Index: i, Status: Skipped, Note: note})
	}
}

func (r *runner) emit(e Event) {
	switch e.Status {
	case OK:
		r.res.OK++
	case Failed:
		r.res.Failed++
	case Skipped:
		r.res.Skipped++
	case RolledBack:
		r.res.OK--
		r.res.RolledBack++
	case Unknown:
		r.res.OK--
		r.res.Unknown++
	}
	if r.report != nil {
		r.report(e)
	}
}

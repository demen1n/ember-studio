package api

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/demen1n/ember-studio/internal/diag"
	"github.com/demen1n/ember-studio/internal/fb"
	"github.com/demen1n/ember-studio/internal/script"
	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// Script events.
const (
	// EventScriptProgress carries a ScriptProgress.
	EventScriptProgress = "script:progress"
	// EventScriptDone carries a ScriptDone.
	EventScriptDone = "script:done"
)

const progressEvery = 100 * time.Millisecond

var kindNames = map[script.Kind]string{
	script.Exec: "exec", script.Commit: "commit", script.Rollback: "rollback", script.SetTerm: "set-term",
	script.AutoDDL: "autoddl", script.Ignored: "ignored", script.Unsupported: "unsupported",
}

// ScriptItem is a statement of a script as the progress panel lists it.
type ScriptItem struct {
	// Start and End are UTF-16 offsets of the statement in the script.
	Start   int    `json:"start"`
	End     int    `json:"end"`
	Kind    string `json:"kind"`
	Preview string `json:"preview"` // the first line
	Note    string `json:"note"`
}

// ScriptPlan is a parsed script.
type ScriptPlan struct {
	Items   []ScriptItem   `json:"items"`
	Summary script.Summary `json:"summary"`
}

// ScriptEvent is the new state of an item.
type ScriptEvent struct {
	Index     int       `json:"index"`
	Status    string    `json:"status"`
	ElapsedMs float64   `json:"elapsedMs"`
	Affected  int64     `json:"affected"`
	Error     *SQLError `json:"error"` // Offset is in the whole script
	Note      string    `json:"note"`
}

// ScriptProgress is a batch of item events of a run.
type ScriptProgress struct {
	RunID  string        `json:"runId"`
	Events []ScriptEvent `json:"events"`
}

// ScriptDone ends a run.
type ScriptDone struct {
	RunID      string  `json:"runId"`
	OK         int     `json:"ok"`
	Failed     int     `json:"failed"`
	Skipped    int     `json:"skipped"`
	RolledBack int     `json:"rolledBack"`
	Unknown    int     `json:"unknown"` // their COMMIT got no answer
	Canceled   bool    `json:"canceled"`
	Error      string  `json:"error"`
	ElapsedMs  float64 `json:"elapsedMs"`
}

// PrepareScript parses a script: the statement list and the summary shown
// before a run on a production server.
func (a *App) PrepareScript(text string) ScriptPlan {
	items := script.Parse(text)
	return ScriptPlan{Items: scriptItems(text, items), Summary: script.Summarize(items)}
}

func scriptItems(text string, items []script.Item) []ScriptItem {
	offs := make([]int, 0, 2*len(items))
	for _, it := range items {
		offs = append(offs, it.Start, it.End)
	}
	u16 := sqlparse.UTF16Offsets(text, offs)
	out := make([]ScriptItem, len(items))
	for i, it := range items {
		preview, _, _ := strings.Cut(strings.TrimSpace(it.SQL), "\n")
		out[i] = ScriptItem{
			Start: u16[2*i], End: u16[2*i+1], Kind: kindNames[it.Kind],
			Preview: strings.TrimSpace(preview), Note: it.Note,
		}
	}
	return out
}

// RunScript starts a script on a connection of its own and returns its
// statements at once; progress comes in script:progress events and the
// end in script:done. runID names the run for the events and CancelScript.
// autoDDL commits each DDL statement at once, as isql does by default.
func (a *App) RunScript(connID, runID, text string, continueOnError, autoDDL bool) (ScriptPlan, error) {
	sess, err := a.session(connID)
	if err != nil {
		return ScriptPlan{}, err
	}
	items := script.Parse(text)
	plan := ScriptPlan{Items: scriptItems(text, items), Summary: script.Summarize(items)}

	ctx, cancel := context.WithCancel(sess.ctx)
	sess.mu.Lock()
	if sess.runs == nil {
		sess.runs = map[string]context.CancelFunc{}
	}
	sess.runs[runID] = cancel
	sess.mu.Unlock()

	r := &scriptRun{a: a, sess: sess, runID: runID, items: items, starts: plan.Items}
	sp := a.op("script.run", connID, "run", runID, "statements", len(items),
		"continueOnError", continueOnError, "autoDDL", autoDDL)
	go func() {
		defer func() {
			cancel()
			sess.mu.Lock()
			delete(sess.runs, runID)
			sess.mu.Unlock()
		}()
		defer a.logPanic("script.run")
		res := r.run(ctx, script.Options{ContinueOnError: continueOnError, AutoDDL: autoDDL})
		sp.Add("ok", res.OK, "failed", res.Failed, "skipped", res.Skipped, "rolledBack", res.RolledBack, "unknown", res.Unknown,
			"canceled", res.Canceled)
		sp.End(res.Err, errAttrs)
	}()
	return plan, nil
}

// CancelScript stops a run; the current statement is interrupted and the
// open transaction rolled back.
func (a *App) CancelScript(connID, runID string) error {
	sess, err := a.session(connID)
	if err != nil {
		return err
	}
	sess.mu.Lock()
	cancel := sess.runs[runID]
	sess.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	return nil
}

// scriptRun executes one script and reports its progress in batches.
type scriptRun struct {
	a      *App
	sess   *session
	runID  string
	items  []script.Item
	starts []ScriptItem

	mu      sync.Mutex
	pending []ScriptEvent
}

func (r *scriptRun) run(ctx context.Context, opt script.Options) script.Result {
	stop := make(chan struct{})
	flushed := make(chan struct{})
	go func() {
		defer close(flushed)
		defer r.a.logPanic("script.progress")
		t := time.NewTicker(progressEvery)
		defer t.Stop()
		for {
			select {
			case <-t.C:
				r.flush()
			case <-stop:
				r.flush()
				return
			}
		}
	}()

	res := r.execute(ctx, opt)
	close(stop)
	<-flushed

	if res.DDLCommitted {
		r.a.reloadMeta(r.sess)
	}
	done := ScriptDone{
		RunID: r.runID, OK: res.OK, Failed: res.Failed, Skipped: res.Skipped, RolledBack: res.RolledBack, Unknown: res.Unknown,
		Canceled: res.Canceled, ElapsedMs: ms(res.Elapsed),
	}
	if res.Err != nil {
		done.Error = res.Err.Error()
	}
	r.a.ui.Emit(EventScriptDone, done)
	return res
}

func (r *scriptRun) execute(ctx context.Context, opt script.Options) (res script.Result) {
	defer diag.Recover(&res.Err) // script:done must come in any case
	att, err := r.sess.conn.Attach(ctx)
	if err != nil {
		return script.Result{Err: err}
	}
	defer func() { _ = att.Close() }()
	utf8Conn := isUTF8(r.sess.conn.Charset())
	opt.Checker = ddlChecker{conn: r.sess.conn, limit: ddlCheckLimit}
	return script.Run(ctx, attBeginner{att}, r.items, opt, func(e script.Event) {
		again := e.Status == script.OK && e.Note != "" && r.items[e.Index].Kind == script.Exec // counted when it ran
		if (e.Status == script.OK || e.Status == script.Failed) && !again {
			attrs := append(sqlAttrs(r.items[e.Index].SQL), "conn", r.sess.view.ID, "run", r.runID,
				"index", e.Index, "affected", e.Affected)
			r.a.ops.Observe("script.statement", e.Elapsed, e.Err, errAttrs, attrs...)
		}
		ev := ScriptEvent{Index: e.Index, Status: string(e.Status), ElapsedMs: ms(e.Elapsed), Affected: e.Affected, Note: e.Note}
		if e.Err != nil {
			ev.Error = sqlError(e.Err, r.items[e.Index].SQL, utf8Conn)
			if ev.Error.Offset >= 0 {
				ev.Error.Offset += r.starts[e.Index].Start
			}
		}
		r.mu.Lock()
		r.pending = append(r.pending, ev)
		r.mu.Unlock()
	})
}

func (r *scriptRun) flush() {
	r.mu.Lock()
	batch := r.pending
	r.pending = nil
	r.mu.Unlock()
	if len(batch) > 0 {
		r.a.ui.Emit(EventScriptProgress, ScriptProgress{RunID: r.runID, Events: batch})
	}
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

// attBeginner starts script transactions on an attachment. Scripts change
// metadata (table ALTER scripts run here too): they take the DDL mode of the
// connection, not the data one.
type attBeginner struct{ att *fb.Attachment }

func (b attBeginner) BeginTx(ctx context.Context) (script.Tx, error) {
	tx, err := b.att.BeginDDL(ctx)
	if err != nil {
		return nil, err
	}
	return runTx{tx}, nil
}

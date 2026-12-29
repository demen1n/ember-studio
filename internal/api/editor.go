package api

import (
	"context"
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/demen1n/ember-studio/internal/config"
	"github.com/demen1n/ember-studio/internal/diag"
	"github.com/demen1n/ember-studio/internal/fb"
	"github.com/demen1n/ember-studio/internal/query"
	"github.com/demen1n/ember-studio/internal/sqlparse"
)

const (
	pageSize = 200   // rows sent with a result
	maxFetch = 10000 // rows per Fetch call
)

// RunPlan is the statement Ctrl+Enter runs.
type RunPlan struct {
	SQL    string   `json:"sql"`
	Start  int      `json:"start"` // UTF-16 offsets in the editor text
	End    int      `json:"end"`
	Params []string `json:"params"` // names to ask for, "1", "2"... for ?
	Error  string   `json:"error"`  // why there is nothing to run
	EndsTx string   `json:"endsTx"` // commit or rollback, when the statement is one
}

// PlanRun picks the statement to run: the selection if there is one,
// otherwise the statement at the cursor. Offsets are UTF-16, as Monaco
// counts them.
func (a *App) PlanRun(text string, cursor, selStart, selEnd int) RunPlan {
	var (
		stmt sqlparse.Statement
		base int
	)
	if selStart != selEnd {
		lo, hi := min(selStart, selEnd), max(selStart, selEnd)
		base = sqlparse.ByteOffset(text, lo)
		sel := text[base:sqlparse.ByteOffset(text, hi)]
		stmts := sqlparse.Split(sel)
		switch {
		case len(stmts) == 0:
			return RunPlan{Error: "В выделении нет операторов"}
		case len(stmts) > 1:
			return RunPlan{Error: "Выделено операторов: " + strconv.Itoa(len(stmts)) + ". Выполните их по одному или скриптом (Ctrl+Shift+Enter)."}
		}
		stmt = stmts[0]
	} else {
		var ok bool
		stmt, ok = sqlparse.StatementAt(text, sqlparse.ByteOffset(text, cursor))
		if !ok {
			return RunPlan{Error: "Нет оператора для выполнения"}
		}
	}

	params := sqlparse.Prepare(stmt.Text).Params
	if params == nil {
		params = []string{}
	}
	return RunPlan{
		SQL:    stmt.Text,
		Start:  sqlparse.UTF16Offset(text, base+stmt.Start),
		End:    sqlparse.UTF16Offset(text, base+stmt.End),
		Params: params,
		EndsTx: endsTx(stmt.Text),
	}
}

func endsTx(stmt string) string {
	switch sqlparse.EndsTransaction(stmt) {
	case sqlparse.Commit:
		return "commit"
	case sqlparse.Rollback:
		return "rollback"
	default:
		return ""
	}
}

// SQLError is a failed statement as the editor shows it.
type SQLError struct {
	Message  string `json:"message"`
	SQLCode  int32  `json:"sqlCode"`
	GDSCode  int    `json:"gdsCode"`
	SQLState string `json:"sqlState"`
	// Offset is the UTF-16 offset of the error in the statement, -1 if the
	// server reported no position.
	Offset int `json:"offset"`
}

// ExecResult is the outcome of Execute. Statement errors come in Error, so
// that the frontend gets codes and position; the Go error is for calls that
// could not run at all.
type ExecResult struct {
	Result query.Result `json:"result"`
	Error  *SQLError    `json:"error"`
}

// Execute runs a statement of a query tab in the editor transaction. A nil
// parameter value is NULL.
func (a *App) Execute(connID, docID, sql string, params map[string]*string) (out ExecResult, err error) {
	sp := a.op("sql.execute", connID, append(sqlAttrs(sql), "params", len(params))...)
	defer func() { endExecute(sp, out, err) }()

	s, err := a.session(connID)
	if err != nil {
		return ExecResult{}, err
	}
	d, tab := s.doc(docID)
	if err := checkParams(s.conn.Charset(), params); err != nil {
		return ExecResult{Result: query.Result{Columns: []query.Column{}, Rows: [][]any{}, Affected: -1, Tx: d.State()}, Error: sqlError(err, sql, false)}, nil
	}

	res, err := d.Execute(tab, sql, params, pageSize)
	a.remember(s, sql, res, err)
	if err != nil {
		res.Tx = d.State()
		return ExecResult{Result: res, Error: sqlError(err, sql, isUTF8(s.conn.Charset()))}, nil
	}
	if res.CommittedDDL {
		a.reloadMeta(s)
	}
	return ExecResult{Result: res}, nil
}

// endExecute logs a statement: errors of the statement itself come in the
// result, not in err.
func endExecute(sp *diag.Span, out ExecResult, err error) {
	r := out.Result
	sp.Add("rows", len(r.Rows), "affected", r.Affected, "more", r.More, "serverMs", r.Elapsed)
	if st := r.Stats; st != nil {
		sp.Add(slog.Group("stats", "fetches", st.Fetches, "reads", st.Reads, "seq", st.SeqReads, "idx", st.IdxReads))
	}
	if err == nil && out.Error != nil {
		sp.Add(slog.Group("sqlerr", "gds", out.Error.GDSCode, "sqlcode", out.Error.SQLCode))
	}
	sp.End(err, errAttrs)
}

// remember keeps a statement in the history, without the passwords in it.
func (a *App) remember(s *session, sql string, res query.Result, err error) {
	sql, secrets := sqlparse.MaskPasswords(sql)
	e := config.HistoryEntry{Time: time.Now(), SQL: sql, Elapsed: res.Elapsed, Rows: res.Affected}
	if len(res.Columns) > 0 {
		e.Rows = int64(len(res.Rows))
	}
	if err != nil {
		e.Error = err.Error()
		for _, secret := range secrets {
			e.Error = strings.ReplaceAll(e.Error, secret, "***") // the server may quote the text it refused
		}
	}
	if res.Stats != nil {
		st := config.ExecStats(*res.Stats)
		e.Stats = &st
	}
	if herr := a.history.Add(s.view.ProfileID, e); herr != nil {
		a.log.Warn("save history", "err", herr)
	}
}

func isUTF8(charset string) bool {
	return strings.EqualFold(charset, "UTF8") || strings.EqualFold(charset, "UNICODE_FSS")
}

// canceledText tells what has become of the transaction of a canceled
// statement.
func canceledText(err error) string {
	switch {
	case errors.Is(err, query.ErrCanceled):
		return "Запрос прерван. Транзакция и её изменения остались."
	case errors.Is(err, query.ErrRolledBack):
		return "Запрос прерван вместе с соединением: сервер не ответил. Транзакция откачена, её изменения потеряны."
	}
	return "Запрос прерван."
}

func sqlError(err error, stmt string, utf8Conn bool) *SQLError {
	if errors.Is(err, query.ErrTooLarge) {
		return &SQLError{Message: "Результат занял бы больше 1 ГБ памяти, чтение остановлено. " +
			"Уменьшите число строк или столбцов с BLOB.", Offset: -1}
	}
	if fb.Canceled(err) {
		return &SQLError{Message: canceledText(err), Offset: -1}
	}
	se, ok := fb.AsServerError(err)
	if !ok {
		return &SQLError{Message: err.Error(), Offset: -1}
	}
	out := &SQLError{Message: se.Message, SQLCode: se.SQLCode, GDSCode: se.GDSCode, SQLState: se.SQLState, Offset: -1}
	if se.Line > 0 {
		out.Offset = sqlparse.UTF16Offset(stmt, sqlparse.PositionOffset(stmt, se.Line, se.Column, utf8Conn))
	}
	return out
}

// reloadMeta starts a reload of the metadata cache after committed DDL and
// tells the frontend when it ends. The caller does not wait: on a large
// database that takes seconds. Whoever reads the schema next does.
func (a *App) reloadMeta(s *session) {
	wait := s.meta.StartReload(a.ctx)
	go func() {
		defer a.logPanic("meta.reload")
		sp := a.op("meta.schema", s.view.ID, "reload", true)
		ctx, cancel := context.WithTimeout(a.ctx, metaTimeout)
		defer cancel()
		_, err := wait(ctx)
		sp.End(err, errAttrs)
		if err == nil {
			a.ui.Emit(EventMetaChanged, s.view.ID)
		}
	}()
}

// Page is a continuation of a result.
type Page struct {
	Rows [][]any `json:"rows"`
	More bool    `json:"more"`
	// Analysis is the work of the statement so far, this page included.
	Analysis *query.Analysis `json:"analysis"`
}

// Fetch reads up to n more rows of the last result of a query tab.
func (a *App) Fetch(connID, docID string, n int) (_ Page, err error) {
	sp := a.op("sql.fetch", connID, "n", n)
	defer func() { sp.End(err, errAttrs) }()
	s, err := a.session(connID)
	if err != nil {
		return Page{}, err
	}
	d, tab := s.doc(docID)
	rows, more, err := d.Fetch(tab, min(max(n, 1), maxFetch))
	return Page{Rows: rows, More: more, Analysis: d.Analysis(tab)}, err
}

// Commit commits the transaction of an editor.
func (a *App) Commit(connID, docID string) (_ query.TxState, err error) {
	sp := a.op("tx.commit", connID)
	defer func() { sp.End(err, errAttrs) }()
	s, err := a.session(connID)
	if err != nil {
		return query.TxState{}, err
	}
	d, _ := s.doc(docID)
	ddl, err := d.Commit()
	if ddl {
		a.reloadMeta(s)
	}
	return d.State(), err
}

// Rollback rolls back the transaction of an editor.
func (a *App) Rollback(connID, docID string) (_ query.TxState, err error) {
	sp := a.op("tx.rollback", connID)
	defer func() { sp.End(err, errAttrs) }()
	s, err := a.session(connID)
	if err != nil {
		return query.TxState{}, err
	}
	d, _ := s.doc(docID)
	err = d.Rollback()
	return d.State(), err
}

// Cancel interrupts the running statement of an editor.
func (a *App) Cancel(connID, docID string) error {
	s, err := a.session(connID)
	if err != nil {
		return err
	}
	d, _ := s.doc(docID)
	d.Cancel()
	return nil
}

// CloseDoc ends the transaction of a closed editor: commit or rollback.
// For "<editor>/<tab>" it closes the result of a query tab only: the
// transaction belongs to the editor.
func (a *App) CloseDoc(connID, docID string, commit bool) (err error) {
	sp := a.op("tx.close", connID, "commit", commit)
	defer func() { sp.End(err, errAttrs) }()
	s, err := a.session(connID)
	if errors.Is(err, ErrUnknownConnection) {
		return nil // already disconnected, everything rolled back
	}
	if err != nil {
		return err
	}

	if editor, tab, ok := strings.Cut(docID, "/"); ok {
		s.mu.Lock()
		d := s.docs[editor]
		s.mu.Unlock()
		if d != nil {
			d.CloseTab(tab)
		}
		return nil
	}

	s.mu.Lock()
	d, ok := s.docs[docID]
	delete(s.docs, docID)
	s.mu.Unlock()
	if !ok {
		return nil
	}
	if commit {
		ddl, err := d.Commit()
		if ddl {
			a.reloadMeta(s)
		}
		if err != nil {
			s.mu.Lock()
			s.docs[docID] = d // keep it: the user decides again
			s.mu.Unlock()
		}
		return err
	}
	d.Cancel()
	return d.Close()
}

// errNotStopped tells why an editor stays open.
var errNotStopped = errors.New("сервер не прервал запрос вовремя. " +
	"Повторите позже или отключитесь от базы, тогда соединение будет разорвано")

// AbortDoc stops the running statement of an editor and ends its transaction
// with a rollback, to close the editor. When the server does not stop the
// statement in time, it fails and the editor stays: the user must see what
// still runs.
func (a *App) AbortDoc(connID, docID string) (err error) {
	sp := a.op("tx.abort", connID)
	defer func() { sp.End(err, errAttrs) }()
	s, err := a.session(connID)
	if errors.Is(err, ErrUnknownConnection) {
		return nil // already disconnected, everything rolled back
	}
	if err != nil {
		return err
	}
	s.mu.Lock()
	d, ok := s.docs[docID]
	s.mu.Unlock()
	if !ok {
		return nil
	}
	if err := d.Abort(stopWait); errors.Is(err, query.ErrBusy) {
		return errNotStopped
	} else if err != nil {
		return err
	}
	s.mu.Lock()
	delete(s.docs, docID)
	s.mu.Unlock()
	return nil
}

// PlanResult is the plan of a statement, or why there is none.
type PlanResult struct {
	Plan  string        `json:"plan"`
	Error *SQLError     `json:"error"`
	Tx    query.TxState `json:"tx"`
}

// Plan returns the plan of a statement without executing it, prepared in
// the editor transaction: the classic PLAN text or, with detailed, the
// explained tree (Firebird 3+).
func (a *App) Plan(connID, docID, sql string, detailed bool) (_ PlanResult, err error) {
	sp := a.op("sql.plan", connID, sqlAttrs(sql)...)
	defer func() { sp.End(err, errAttrs) }()
	s, err := a.session(connID)
	if err != nil {
		return PlanResult{}, err
	}
	d, _ := s.doc(docID)
	plan, err := d.Plan(sql, detailed)
	if err != nil {
		return PlanResult{Error: sqlError(err, sql, isUTF8(s.conn.Charset())), Tx: d.State()}, nil
	}
	return PlanResult{Plan: plan, Tx: d.State()}, nil
}

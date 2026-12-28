package stepper

import (
	"fmt"
	"slices"

	"github.com/demen1n/ember-studio/internal/psql"
)

// refusal tells why the debugger cannot run a statement, empty if it can.
func (s *scope) refusal(st psql.Statement) string {
	switch st := st.(type) {
	case *psql.OpenCursor, *psql.CloseCursor, *psql.Fetch:
		return "Явные курсоры (OPEN, FETCH, CLOSE) отладчик пока не выполняет."
	case *psql.Session:
		return "Оператор меняет настройки соединения, они остались бы и после отладки. Отладчик его не выполняет."
	case *psql.Return:
		return "RETURN есть только в функциях, их отладчик пока не выполняет."
	case *psql.Raise:
		if st.Name.Name == "" {
			return "EXCEPTION без имени повторяет обработанную ошибку, а WHEN … DO отладчик пока не выполняет."
		}
	case *psql.Autonomous:
		if s.leaves(st.Body) {
			return "В автономной транзакции есть SUSPEND, EXIT, LEAVE или CONTINUE: целиком отладчик её выполнить не может."
		}
	}
	for _, n := range targets(st) {
		if n.Qualifier != "" || len(s.named([]psql.Name{n})) == 0 {
			return fmt.Sprintf("Отладчик не знает переменную %s.", n.Of(s.src))
		}
	}
	if c := s.cursorIn(s.executed(st)); c != "" {
		return fmt.Sprintf("Обращение к строке курсора %s отладчик пока не выполняет.", c)
	}
	return ""
}

// leaves finds statements that go out of a body run as a whole.
func (s *scope) leaves(body psql.Statement) bool {
	found := false
	walk(body, func(st psql.Statement) {
		switch st.(type) {
		case *psql.Suspend, *psql.Exit, *psql.Leave, *psql.Continue, *psql.Return:
			found = true
		}
	})
	return found
}

// lasting tells what a statement does that a rollback will not undo, empty
// if nothing of the kind is seen in it.
func lasting(st psql.Statement) string {
	var d psql.Dynamic
	switch st := st.(type) {
	case *psql.Autonomous:
		return "Блок IN AUTONOMOUS TRANSACTION выполнится целиком и сам сделает Commit: Rollback отладчика его не отменит."
	case *psql.ExecuteStatement:
		d = st.Exec
	case *psql.ForExecute:
		d = st.Exec
	default:
		return ""
	}
	switch {
	case d.Autonomous:
		return "EXECUTE STATEMENT выполнится в автономной транзакции: Rollback отладчика его не отменит."
	case !d.DataSource.Empty():
		return "EXECUTE STATEMENT выполнится в другом соединении: Rollback отладчика может его не отменить."
	}
	return ""
}

// targets are the variables a statement assigns.
func targets(st psql.Statement) []psql.Name {
	switch st := st.(type) {
	case *psql.Assign:
		return []psql.Name{st.Target}
	case *psql.SQL:
		return st.Into
	case *psql.ExecuteProcedure:
		return st.Into
	case *psql.ExecuteStatement:
		return st.Exec.Into
	case *psql.ForSelect:
		return st.Into
	case *psql.ForExecute:
		return st.Exec.Into
	}
	return nil
}

// executed is the text of a statement that the server gets, without the
// statements that the debugger steps through.
func (s *scope) executed(st psql.Statement) string {
	switch st := st.(type) {
	case *psql.If:
		return st.Cond.Of(s.src)
	case *psql.While:
		return st.Cond.Of(s.src)
	case *psql.ForSelect:
		return st.Query.Of(s.src)
	case *psql.ForExecute:
		return s.head(st).Of(s.src)
	}
	return st.Range().Of(s.src)
}

// head is the part of a statement before the ones it governs.
func (s *scope) head(st psql.Statement) psql.Span {
	span := st.Range()
	switch st := st.(type) {
	case *psql.If:
		span.End = st.Cond.End + 1
	case *psql.While:
		span.End = st.Cond.End + 1
	case *psql.ForSelect:
		span.End = st.Body.Range().Start
	case *psql.ForExecute:
		span.End = st.Body.Range().Start
	case *psql.Autonomous:
		span.End = st.Body.Range().Start
	}
	return span
}

// lines are the lines where a breakpoint may stand: a statement starts there.
func (s *scope) lines(body psql.Statement) []int {
	var out []int
	inside := map[psql.Statement]bool{} // of autonomous transactions
	walk(body, func(st psql.Statement) {
		if a, ok := st.(*psql.Autonomous); ok {
			walk(a.Body, func(x psql.Statement) { inside[x] = true })
		}
		if _, ok := st.(*psql.Block); !ok && !inside[st] {
			out = append(out, position(s.src, st.Range().Start).Line)
		}
	})
	slices.Sort(out)
	return slices.Compact(out)
}

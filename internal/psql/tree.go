// Package psql parses procedures, functions, triggers, packages and EXECUTE
// BLOCK into a tree of statements for the debugger.
//
// Expressions and queries stay spans of the source: the server evaluates
// them. A construct the parser does not know is an error, never skipped.
package psql

// Span is a part of the source, in bytes. The zero Span means "absent".
type Span struct{ Start, End int }

// Range returns the span itself: every node that embeds Span has it.
func (s Span) Range() Span { return s }

// Empty reports an absent part.
func (s Span) Empty() bool { return s.End == s.Start }

// Of returns the text of the span in the source it was parsed from.
func (s Span) Of(src string) string { return src[s.Start:s.End] }

// Name is a reference to a variable, cursor, exception or routine: names are
// in upper case unless quoted. The qualifier is a package, NEW, OLD or a cursor.
type Name struct {
	Span
	Qualifier string
	Name      string
}

// Kind is the kind of a unit or a routine.
type Kind int

// Kinds. A unit may be any of them, a routine is never a package.
const (
	Procedure Kind = iota
	Function
	Trigger
	ExecuteBlock
	Package
	PackageBody
)

// Unit is one parsed statement.
type Unit struct {
	Span
	Kind     Kind
	Name     Name   // zero for EXECUTE BLOCK
	Security string // DEFINER, INVOKER or empty
	Table    Name   // of a table trigger
	Event    Span   // of a trigger: BEFORE INSERT OR UPDATE POSITION 0
	// Routines has one element unless the unit is a package.
	Routines []*Routine
}

// Routine is something with parameters and a body.
type Routine struct {
	Span
	Kind     Kind
	Name     Name
	In, Out  []*Variable
	Returns  *Variable // of a function, without a name
	External Span      // NAME '...' ENGINE ...: the body is outside the database
	// Body is nil for an external routine and for a declaration without a
	// body: in a package header, or ahead of the definition.
	Body         *Block
	Declarations []Declaration
}

// Declaration is a *Variable, a *Cursor or a *Routine.
type Declaration interface {
	Range() Span
	declaration()
}

// Variable is a local variable or a parameter.
type Variable struct {
	Span
	Name    Name
	Type    Span // without NOT NULL and COLLATE
	NotNull bool
	Collate Name
	Default Span
}

// Cursor is DECLARE name CURSOR FOR (query).
type Cursor struct {
	Span
	Name   Name
	Scroll bool
	Query  Span
}

func (*Variable) declaration() {}
func (*Cursor) declaration()   {}
func (*Routine) declaration()  {}

// Statement is a statement of a body. Its span has the final semicolon.
type Statement interface {
	Range() Span
	statement()
}

// Statements.
type (
	// Block is BEGIN ... END with its WHEN handlers.
	Block struct {
		Span
		Statements []Statement
		Handlers   []*Handler
	}
	// Assign is target = value.
	Assign struct {
		Span
		Target Name
		Value  Span
	}
	// If is IF (cond) THEN ... ELSE ...; Else may be nil.
	If struct {
		Span
		Cond Span
		Then Statement
		Else Statement
	}
	// While is WHILE (cond) DO.
	While struct {
		Span
		Label string
		Cond  Span
		Body  Statement
	}
	// ForSelect is FOR query INTO ... AS CURSOR ... DO.
	ForSelect struct {
		Span
		Label  string
		Query  Span
		Into   []Name
		Cursor Name
		Body   Statement
	}
	// ForExecute is FOR EXECUTE STATEMENT ... INTO ... DO.
	ForExecute struct {
		Span
		Label string
		Exec  Dynamic
		Body  Statement
	}
	// SQL is a singleton SELECT or a DML statement.
	SQL struct {
		Span
		Verb  string // the first word: SELECT, WITH, INSERT ...
		Query Span   // without INTO of the variables
		Into  []Name
	}
	// ExecuteProcedure is EXECUTE PROCEDURE ... RETURNING_VALUES.
	ExecuteProcedure struct {
		Span
		Name Name
		Args []Span
		Into []Name
	}
	// ExecuteStatement is EXECUTE STATEMENT outside FOR.
	ExecuteStatement struct {
		Span
		Exec Dynamic
	}
	// Call is a function called as a statement: its result is dropped.
	Call struct {
		Span
		Name Name
		Args []Span
	}
	// Raise is EXCEPTION; without a name it raises the handled one again.
	Raise struct {
		Span
		Name    Name
		Message Span
		Using   []Span
	}
	// OpenCursor is OPEN.
	OpenCursor struct {
		Span
		Cursor Name
	}
	// CloseCursor is CLOSE.
	CloseCursor struct {
		Span
		Cursor Name
	}
	// Fetch is FETCH; Direction is empty or NEXT, PRIOR, FIRST, LAST,
	// ABSOLUTE, RELATIVE, the last two with an Offset.
	Fetch struct {
		Span
		Cursor    Name
		Direction string
		Offset    Span
		Into      []Name
	}
	// Leave is LEAVE or BREAK.
	Leave struct {
		Span
		Label string
	}
	// Continue is CONTINUE.
	Continue struct {
		Span
		Label string
	}
	// Suspend is SUSPEND.
	Suspend struct{ Span }
	// Exit is EXIT.
	Exit struct{ Span }
	// Return is RETURN value.
	Return struct {
		Span
		Value Span
	}
	// Autonomous is IN AUTONOMOUS TRANSACTION DO.
	Autonomous struct {
		Span
		Body Statement
	}
	// PostEvent is POST_EVENT.
	PostEvent struct {
		Span
		Event Span
	}
	// Session is a session management statement: SET ROLE, SET BIND,
	// ALTER SESSION RESET ... It stays in force after the routine.
	Session struct {
		Span
		Text Span // without the semicolon
	}
)

func (*Block) statement()            {}
func (*Assign) statement()           {}
func (*If) statement()               {}
func (*While) statement()            {}
func (*ForSelect) statement()        {}
func (*ForExecute) statement()       {}
func (*SQL) statement()              {}
func (*ExecuteProcedure) statement() {}
func (*ExecuteStatement) statement() {}
func (*Call) statement()             {}
func (*Raise) statement()            {}
func (*OpenCursor) statement()       {}
func (*CloseCursor) statement()      {}
func (*Fetch) statement()            {}
func (*Leave) statement()            {}
func (*Continue) statement()         {}
func (*Suspend) statement()          {}
func (*Exit) statement()             {}
func (*Return) statement()           {}
func (*Autonomous) statement()       {}
func (*PostEvent) statement()        {}
func (*Session) statement()          {}

// Handler is WHEN ... DO of a block.
type Handler struct {
	Span
	Conditions []Condition
	Body       Statement
}

// Condition is what a handler catches. Kind is ANY, SQLCODE, GDSCODE,
// SQLSTATE or EXCEPTION, Value is what follows it in the source.
type Condition struct {
	Kind  string
	Value Span
}

// Dynamic is the inside of EXECUTE STATEMENT.
type Dynamic struct {
	SQL    Span
	Params []DynamicParam
	// Connection of the statement; all empty for the current one.
	DataSource, User, Password, Role Span
	Autonomous                       bool // WITH AUTONOMOUS TRANSACTION
	CallerPrivileges                 bool
	Into                             []Name
}

// DynamicParam is a value for a parameter, by position if Name is empty.
type DynamicParam struct {
	Name   string
	Excess bool // the statement may have no such parameter
	Value  Span
}

// Package meta loads database metadata from the RDB$ system tables into an
// in-memory model, keeps it cached per connection and extracts DDL.
package meta

import (
	"github.com/demen1n/ember-studio/internal/fbtypes"
)

// Schema is the metadata of one database. Every slice is sorted by name.
type Schema struct {
	Charset  string // default character set of the database
	Charsets []Charset
	// UserCollations are the names of collations made by CREATE COLLATION.
	UserCollations []string
	Domains        []*Domain
	Tables         []*Table // tables and global temporary tables
	Views          []*View
	Procedures     []*Procedure // without packaged procedures
	Functions      []*Function  // without packaged functions
	Packages       []*Package
	Triggers       []*Trigger // all triggers: DML, database and DDL
	Generators     []*Generator
	Exceptions     []*Exception
	Roles          []*Role
	Indices        []*Index // all indices, including those of constraints
	Grants         []Grant  // in the order of CompareGrants; empty without bodies

	outline bool      // loaded without bodies, see LoadOutline
	filled  objectRef // the object WithBodies filled in
}

// objectRef names an object of a kind.
type objectRef struct {
	kind Kind
	name string
}

// Charset is a character set with its collations, the default one first.
type Charset struct {
	Name       string   `json:"name"`
	Collations []string `json:"collations"`
}

// DataType is a column, domain or parameter type with its text attributes.
type DataType struct {
	fbtypes.Type
	Charset   string // empty for non-text types
	Collation string // empty for the default collation of the charset
}

// Domain is a user domain; implicit RDB$n domains of columns are not listed.
type Domain struct {
	Name        string
	Type        DataType
	NotNull     bool
	Default     string // source after DEFAULT
	Check       string // full CHECK (...) clause
	Description string
	System      bool
}

// TableKind distinguishes regular and temporary tables.
type TableKind int

// Table kinds, from RDB$RELATION_TYPE.
const (
	TablePersistent TableKind = iota
	TableGTTPreserve
	TableGTTDelete
	TableExternal
)

// Table is a table with its columns and constraints.
type Table struct {
	Name         string
	Kind         TableKind
	ExternalFile string
	Security     Security // of its triggers
	Fields       []*Field // by position
	Constraints  []*Constraint
	Description  string
	System       bool
}

// View is a view and its columns.
type View struct {
	Name        string
	Source      string // the SELECT
	Fields      []*Field
	DependsOn   []string // tables and views it reads
	Description string
	System      bool
}

// Identity describes an identity column (FB3+).
type Identity struct {
	Always    bool // GENERATED ALWAYS (FB4+); otherwise BY DEFAULT
	Generator string
	Start     int64
	Increment int64
}

// Field is a column of a table or view.
type Field struct {
	Name     string
	Position int
	Domain   string   // user domain, empty for an implicit RDB$n domain
	Type     DataType // effective type, collation included
	// OwnCollation is the collation declared on the column: for a domain
	// column, only one that differs from the domain's.
	OwnCollation string
	NotNull      bool   // declared on the column itself
	Default      string // column-level default, source after DEFAULT
	Computed     string // COMPUTED BY expression, with parentheses
	Identity     *Identity
	Description  string
}

// ConstraintKind is the type of a table constraint.
type ConstraintKind string

// Constraint kinds as stored in RDB$RELATION_CONSTRAINTS.
const (
	PrimaryKey ConstraintKind = "PRIMARY KEY"
	Unique     ConstraintKind = "UNIQUE"
	ForeignKey ConstraintKind = "FOREIGN KEY"
	Check      ConstraintKind = "CHECK"
)

// Constraint is a PK, UNIQUE, FK or CHECK constraint. NOT NULL constraints
// are folded into Field.NotNull.
type Constraint struct {
	Name      string
	Kind      ConstraintKind
	Fields    []string
	Index     string // supporting index of PK, UNIQUE and FK
	RefTable  string // FK only
	RefFields []string
	OnUpdate  string // RESTRICT (NO ACTION), CASCADE, SET NULL, SET DEFAULT
	OnDelete  string
	Check     string // full CHECK (...) clause
}

// Index is an index of a table.
type Index struct {
	Name        string
	Table       string
	Unique      bool
	Descending  bool
	Inactive    bool
	Fields      []string
	Expression  string   // COMPUTED BY source, with parentheses
	Condition   string   // partial index, WHERE ... (FB5)
	Constraint  string   // the constraint the index supports
	Statistics  *float64 // selectivity when it was last computed, nil if never
	Description string
	System      bool
}

// Param is a parameter of a procedure or function.
type Param struct {
	Name        string
	Domain      string // user domain, empty for an implicit one
	TypeOf      bool   // TYPE OF domain or column
	TypeOfTable string // TYPE OF COLUMN table.column
	TypeOfField string
	Type        DataType
	NotNull     bool
	Default     string // source after = or DEFAULT
	Description string
	Mechanism   Mechanism // arguments of legacy UDFs only; they have no names
}

// ProcedureKind is selectable or executable.
type ProcedureKind int

// Procedure kinds, from RDB$PROCEDURE_TYPE.
const (
	ProcedureLegacy     ProcedureKind = 0
	ProcedureSelectable ProcedureKind = 1
	ProcedureExecutable ProcedureKind = 2
)

// Procedure is a stored procedure.
type Procedure struct {
	Name        string
	Package     string
	Kind        ProcedureKind
	Private     bool // packaged, declared only in the body
	Security    Security
	Inputs      []*Param
	Outputs     []*Param
	Source      string // body after AS
	Description string
	System      bool
}

// Function is a PSQL function (FB3+) or a legacy UDF.
type Function struct {
	Name          string
	Package       string
	Private       bool // packaged, declared only in the body
	Security      Security
	Inputs        []*Param
	Returns       *Param
	ReturnArg     int // RETURNS PARAMETER n of a legacy UDF, 0 for a plain result
	Deterministic bool
	Source        string // body after AS; empty for a UDF
	Module        string // UDF library; set for legacy UDFs only
	Entrypoint    string
	Description   string
	System        bool
}

// Package is a PSQL package (FB3+).
type Package struct {
	Name        string
	Header      string   // after AS
	Body        string   // after AS, empty when no body exists
	Security    Security // of its routines
	Procedures  []*Procedure
	Functions   []*Function
	Description string
	System      bool
}

// Trigger is a table, database or DDL trigger. CHECK constraint triggers
// are not listed.
type Trigger struct {
	Name        string
	Table       string // empty for database and DDL triggers
	Type        TriggerType
	RawType     int64
	Position    int
	Inactive    bool
	Security    Security
	Source      string // from AS on
	Description string
	System      bool
}

// Generator is a sequence. Identity generators are System.
type Generator struct {
	Name        string
	Start       int64
	Increment   int64
	Identity    bool
	Description string
	System      bool
}

// Exception is a user exception.
type Exception struct {
	Name        string
	Message     string
	Description string
	System      bool
}

// Role is a role.
type Role struct {
	Name        string
	Owner       string
	Description string
	System      bool
}

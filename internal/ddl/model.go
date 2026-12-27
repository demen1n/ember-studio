package ddl

// Table is a table as the editor holds it. Fields named Orig* and the
// names of existing constraints tie the edited objects to the server ones.
type Table struct {
	Name string `json:"name"`
	// Temporary is "", "PRESERVE" or "DELETE" (ON COMMIT ... ROWS); it is
	// set when a table is created and not changed afterwards.
	Temporary string `json:"temporary"`
	// Security is SQL SECURITY of the triggers: DEFINER, INVOKER or empty.
	Security    string       `json:"security"`
	Columns     []Column     `json:"columns"` // in position order
	PrimaryKey  *Key         `json:"primaryKey"`
	Uniques     []Key        `json:"uniques"`
	ForeignKeys []ForeignKey `json:"foreignKeys"`
	Checks      []Check      `json:"checks"`
	Indices     []Index      `json:"indices"` // without the indices of constraints
	Description string       `json:"description"`
}

// Column is a column of a table.
type Column struct {
	Name     string   `json:"name"`
	OrigName string   `json:"origName"` // the name on the server, "" for a new column
	Domain   string   `json:"domain"`   // when set, the type comes from the domain
	Type     TypeSpec `json:"type"`
	// Collation of the column; for a domain column, only one that differs
	// from the domain's.
	Collation   string    `json:"collation"`
	NotNull     bool      `json:"notNull"`  // identity columns are always NOT NULL
	Default     string    `json:"default"`  // source after DEFAULT
	Computed    string    `json:"computed"` // COMPUTED BY expression
	Identity    *Identity `json:"identity"`
	Description string    `json:"description"`
}

// Identity makes a column GENERATED ... AS IDENTITY (FB3+).
type Identity struct {
	Always bool `json:"always"` // GENERATED ALWAYS (FB4+), else BY DEFAULT
	// Start is the START WITH of a new column; the server keeps it and it
	// is not changed afterwards.
	Start     int64 `json:"start"`
	Increment int64 `json:"increment"` // 0 or 1 for the default; other values FB4+
	// Restart, when set, restarts the sequence of an existing column; it
	// is an action, the server does not store it.
	Restart *int64 `json:"restart"`
}

// Key is a PRIMARY KEY or UNIQUE constraint. An empty name lets the server
// name a new constraint.
type Key struct {
	Name    string   `json:"name"`
	Columns []string `json:"columns"`
}

// ForeignKey is a FOREIGN KEY constraint.
type ForeignKey struct {
	Name       string   `json:"name"`
	Columns    []string `json:"columns"`
	RefTable   string   `json:"refTable"`
	RefColumns []string `json:"refColumns"`
	OnUpdate   string   `json:"onUpdate"` // "", CASCADE, SET NULL, SET DEFAULT, NO ACTION
	OnDelete   string   `json:"onDelete"`
}

// Check is a CHECK constraint.
type Check struct {
	Name      string `json:"name"`
	Condition string `json:"condition"` // the condition, without CHECK
}

// Index is an index of the table that does not belong to a constraint.
type Index struct {
	Name        string   `json:"name"`
	Unique      bool     `json:"unique"`
	Descending  bool     `json:"descending"`
	Active      bool     `json:"active"`
	Columns     []string `json:"columns"`
	Expression  string   `json:"expression"` // COMPUTED BY, instead of columns
	Condition   string   `json:"condition"`  // partial index, without WHERE (FB5+)
	Description string   `json:"description"`
}

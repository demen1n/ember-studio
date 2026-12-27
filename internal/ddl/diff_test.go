package ddl

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func intCol(name string) Column {
	return Column{Name: name, OrigName: name, Type: TypeSpec{Name: "INTEGER"}}
}

func varchar(name string, n int) Column {
	return Column{Name: name, OrigName: name, Type: TypeSpec{Name: "VARCHAR", Length: n}}
}

// base is the server version of the table in the tests.
func base() *Table {
	id := intCol("ID")
	id.NotNull = true
	return &Table{
		Name:       "ORDERS",
		Columns:    []Column{id, varchar("NAME", 40), intCol("QTY")},
		PrimaryKey: &Key{Name: "PK_ORDERS", Columns: []string{"ID"}},
		Checks:     []Check{{Name: "CHK_QTY", Condition: "QTY > 0"}},
		Indices:    []Index{{Name: "IX_NAME", Active: true, Columns: []string{"NAME"}}},
	}
}

func clonedTable(t *Table) *Table {
	c := *t
	c.Columns = append([]Column{}, t.Columns...)
	if t.PrimaryKey != nil {
		pk := *t.PrimaryKey
		c.PrimaryKey = &pk
	}
	c.Checks = append([]Check{}, t.Checks...)
	c.Indices = append([]Index{}, t.Indices...)
	c.Uniques = append([]Key{}, t.Uniques...)
	c.ForeignKeys = append([]ForeignKey{}, t.ForeignKeys...)
	return &c
}

func TestDiff(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		edit    func(t *Table)
		major   int
		want    []string
		danger  []string // fragments of Danger, in statement order
		blocked string   // fragment of a Blocked reason
	}{
		{name: "nothing", edit: func(*Table) {}, want: nil},
		{
			name: "SQL SECURITY", edit: func(t *Table) { t.Security = "DEFINER" },
			want: []string{"ALTER TABLE ORDERS ALTER SQL SECURITY DEFINER"},
		},
		{
			name: "add column",
			edit: func(t *Table) {
				c := Column{Name: "NOTE", Type: TypeSpec{Name: "VARCHAR", Length: 100, Charset: "WIN1251"}, Default: "''"}
				t.Columns = append(t.Columns, c)
			},
			want: []string{`ALTER TABLE ORDERS ADD NOTE VARCHAR(100) CHARACTER SET WIN1251 DEFAULT ''`},
		},
		{
			name: "drop column is dangerous",
			edit: func(t *Table) { t.Columns, t.Checks = t.Columns[:2], nil },
			want: []string{
				"ALTER TABLE ORDERS DROP CONSTRAINT CHK_QTY", "ALTER TABLE ORDERS DROP QTY",
			},
			blocked: "",
			danger:  []string{"", "удаляется столбец QTY"},
		},
		{
			name: "rename keeps constraints and indices",
			edit: func(t *Table) {
				t.Columns[1].Name = "TITLE"
				t.Indices[0].Columns = []string{"TITLE"}
			},
			want: []string{"ALTER TABLE ORDERS ALTER COLUMN NAME TO TITLE"},
		},
		{
			name: "widen varchar",
			edit: func(t *Table) { t.Columns[1].Type.Length = 80 },
			want: []string{"ALTER TABLE ORDERS ALTER COLUMN NAME TYPE VARCHAR(80)"},
		},
		{
			name:    "narrow varchar is impossible",
			edit:    func(t *Table) { t.Columns[1].Type.Length = 20 },
			blocked: "Firebird не уменьшает длину строки",
		},
		{
			name: "integer to bigint is safe",
			edit: func(t *Table) { t.Columns[2].Type.Name = "BIGINT" },
			want: []string{"ALTER TABLE ORDERS ALTER COLUMN QTY TYPE BIGINT"},
		},
		{
			name: "key column type: the key is re-created around it",
			edit: func(t *Table) { t.Columns[0].Type.Name = "BIGINT" },
			want: []string{
				"ALTER TABLE ORDERS DROP CONSTRAINT PK_ORDERS",
				"ALTER TABLE ORDERS ALTER COLUMN ID TYPE BIGINT",
				"ALTER TABLE ORDERS ADD CONSTRAINT PK_ORDERS PRIMARY KEY (ID)",
			},
		},
		{
			name:    "integer to smallint is impossible",
			edit:    func(t *Table) { t.Columns[2].Type.Name = "SMALLINT" },
			blocked: "не уменьшает целую часть",
		},
		{
			name: "integer to varchar",
			edit: func(t *Table) { t.Columns[2].Type = TypeSpec{Name: "VARCHAR", Length: 20} },
			want: []string{"ALTER TABLE ORDERS ALTER COLUMN QTY TYPE VARCHAR(20)"},
		},
		{
			name:    "varchar to integer is impossible",
			edit:    func(t *Table) { t.Columns[1].Type = TypeSpec{Name: "INTEGER"} },
			blocked: "не меняет строковый тип на INTEGER",
		},
		{
			name:   "integer to numeric is safe",
			edit:   func(t *Table) { t.Columns[2].Type = TypeSpec{Name: "NUMERIC", Precision: 18, Scale: 0} },
			want:   []string{"ALTER TABLE ORDERS ALTER COLUMN QTY TYPE NUMERIC(18,0)"},
			danger: []string{""},
		},
		{
			name:    "charset change is impossible",
			edit:    func(t *Table) { t.Columns[1].Type.Charset = "WIN1251" },
			blocked: "не меняет кодировку",
		},
		{
			name: "domain",
			edit: func(t *Table) { t.Columns[1].Domain = "D_NAME" },
			want: []string{`ALTER TABLE ORDERS ALTER COLUMN NAME TYPE D_NAME`},
		},
		{
			name: "default and not null",
			edit: func(t *Table) {
				t.Columns[2].Default = "1"
				t.Columns[2].NotNull = true
				t.Columns[0].NotNull = false
				t.PrimaryKey = nil
			},
			want: []string{
				"ALTER TABLE ORDERS DROP CONSTRAINT PK_ORDERS",
				"ALTER TABLE ORDERS ALTER COLUMN ID DROP NOT NULL",
				"ALTER TABLE ORDERS ALTER COLUMN QTY SET DEFAULT 1",
				"ALTER TABLE ORDERS ALTER COLUMN QTY SET NOT NULL",
			},
		},
		{
			name: "drop default",
			edit: func(t *Table) { t.Columns[1].Default = "" },
			want: []string{"ALTER TABLE ORDERS ALTER COLUMN NAME DROP DEFAULT"},
		},
		{
			name: "position",
			edit: func(t *Table) { t.Columns = []Column{t.Columns[2], t.Columns[0], t.Columns[1]} },
			want: []string{"ALTER TABLE ORDERS ALTER COLUMN QTY POSITION 1"},
		},
		{
			name: "new column moved first",
			edit: func(t *Table) {
				t.Columns = append([]Column{intCol("NEW_ID")}, t.Columns...)
				t.Columns[0].OrigName = ""
			},
			want: []string{"ALTER TABLE ORDERS ADD NEW_ID INTEGER", "ALTER TABLE ORDERS ALTER COLUMN NEW_ID POSITION 1"},
		},
		{
			name: "change check",
			edit: func(t *Table) { t.Checks[0].Condition = "QTY >= 0" },
			want: []string{"ALTER TABLE ORDERS DROP CONSTRAINT CHK_QTY", "ALTER TABLE ORDERS ADD CONSTRAINT CHK_QTY CHECK (QTY >= 0)"},
		},
		{
			name: "add unique and foreign key",
			edit: func(t *Table) {
				t.Uniques = []Key{{Columns: []string{"NAME"}}}
				t.ForeignKeys = []ForeignKey{{Name: "FK_C", Columns: []string{"QTY"}, RefTable: "CUSTOMER", OnDelete: "CASCADE"}}
			},
			want: []string{
				"ALTER TABLE ORDERS ADD UNIQUE (NAME)",
				"ALTER TABLE ORDERS ADD CONSTRAINT FK_C FOREIGN KEY (QTY) REFERENCES CUSTOMER ON DELETE CASCADE",
			},
		},
		{
			name: "index changes",
			edit: func(t *Table) {
				t.Indices[0].Active = false
				t.Indices = append(t.Indices, Index{Name: "IX_QTY", Descending: true, Columns: []string{"QTY"}, Active: true})
			},
			want: []string{"ALTER INDEX IX_NAME INACTIVE", "CREATE DESC INDEX IX_QTY ON ORDERS (QTY)"},
		},
		{
			name: "index columns change recreates it",
			edit: func(t *Table) { t.Indices[0].Columns = []string{"NAME", "QTY"} },
			want: []string{"DROP INDEX IX_NAME", "CREATE INDEX IX_NAME ON ORDERS (NAME, QTY)"},
		},
		{
			name:  "partial index needs FB5",
			edit:  func(t *Table) { t.Indices[0].Condition = "QTY > 0" },
			major: 4, blocked: "частичные индексы",
			want: []string{"DROP INDEX IX_NAME", "CREATE INDEX IX_NAME ON ORDERS (NAME) WHERE QTY > 0"},
		},
		{
			name:    "int128 needs FB4",
			edit:    func(t *Table) { t.Columns[2].Type.Name = "INT128" },
			major:   3,
			blocked: "тип INT128 доступен с Firebird 4",
			want:    []string{"ALTER TABLE ORDERS ALTER COLUMN QTY TYPE INT128"},
		},
		{
			name:    "make an existing column identity",
			edit:    func(t *Table) { t.Columns[2].Identity = &Identity{} },
			blocked: "нельзя сделать IDENTITY",
		},
		{
			name:    "pk needs not null",
			edit:    func(t *Table) { t.PrimaryKey.Columns = []string{"NAME"} },
			blocked: "столбец первичного ключа NAME должен быть NOT NULL",
			want:    []string{"ALTER TABLE ORDERS DROP CONSTRAINT PK_ORDERS", "ALTER TABLE ORDERS ADD CONSTRAINT PK_ORDERS PRIMARY KEY (NAME)"},
		},
		{
			name:    "unknown column in a key",
			edit:    func(t *Table) { t.Uniques = []Key{{Name: "UQ", Columns: []string{"NOPE"}}} },
			blocked: "UNIQUE UQ: нет столбца NOPE",
			want:    []string{"ALTER TABLE ORDERS ADD CONSTRAINT UQ UNIQUE (NOPE)"},
		},
		{
			name:    "collation of an existing column",
			edit:    func(t *Table) { t.Columns[1].Collation = "UNICODE_CI" },
			blocked: "не меняет COLLATE",
		},
		{
			name: "descriptions",
			edit: func(t *Table) {
				t.Description = "заказы"
				t.Columns[0].Description = "it's id"
			},
			want: []string{"COMMENT ON COLUMN ORDERS.ID IS 'it''s id'", "COMMENT ON TABLE ORDERS IS 'заказы'"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			from := base()
			from.Columns[1].Default = "''"
			to := clonedTable(from)
			tt.edit(to)
			major := tt.major
			if major == 0 {
				major = 5
			}
			p := Diff(from, to, major)
			var got []string
			for _, s := range p.Statements {
				got = append(got, s.SQL)
			}
			if tt.want != nil || len(got) > 0 {
				assert.Equal(t, tt.want, got)
			}
			for i, d := range tt.danger {
				require.Less(t, i, len(p.Statements))
				if d == "" {
					assert.Empty(t, p.Statements[i].Danger)
				} else {
					assert.Contains(t, p.Statements[i].Danger, d)
				}
			}
			if tt.blocked == "" {
				assert.Empty(t, p.Blocked)
			} else {
				assert.Contains(t, strings.Join(p.Blocked, "\n"), tt.blocked)
			}
		})
	}
}

// TestDiffRetypedForeignKey: a foreign key over a column whose type
// changes, or over a key of its own table that does, is re-created.
func TestDiffRetypedForeignKey(t *testing.T) {
	t.Parallel()
	from := base()
	from.Columns = append(from.Columns, intCol("PARENT"))
	from.ForeignKeys = []ForeignKey{{Name: "FK_PARENT", Columns: []string{"PARENT"}, RefTable: "ORDERS", RefColumns: []string{"ID"}}}
	for _, col := range []int{0, 3} {
		to := clonedTable(from)
		to.Columns[col].Type.Name = "BIGINT"
		stmts := Diff(from, to, 5).Statements
		got := make([]string, 0, len(stmts))
		for _, s := range stmts {
			got = append(got, s.SQL)
		}
		assert.Contains(t, got, "ALTER TABLE ORDERS DROP CONSTRAINT FK_PARENT", col)
		assert.Equal(t, "ALTER TABLE ORDERS ADD CONSTRAINT FK_PARENT FOREIGN KEY (PARENT) REFERENCES ORDERS (ID)", got[len(got)-1], col)
	}
}

func TestDiffIdentity(t *testing.T) {
	t.Parallel()
	from := &Table{Name: "T", Columns: []Column{{Name: "ID", OrigName: "ID", Type: TypeSpec{Name: "BIGINT"}, Identity: &Identity{Start: 1}}}}
	to := clonedTable(from)
	restart := int64(100)
	to.Columns[0].Identity = &Identity{Always: true, Start: 1, Increment: 5, Restart: &restart}
	p := Diff(from, to, 5)
	require.Empty(t, p.Blocked)
	assert.Equal(t, []Statement{
		{SQL: "ALTER TABLE T ALTER COLUMN ID SET GENERATED ALWAYS"},
		{SQL: "ALTER TABLE T ALTER COLUMN ID SET INCREMENT BY 5"},
		{SQL: "ALTER TABLE T ALTER COLUMN ID RESTART WITH 100"},
	}, p.Statements)

	to.Columns[0].Identity = &Identity{Start: 7}
	assert.Contains(t, Diff(from, to, 5).Blocked[0], "начальное значение IDENTITY")

	to.Columns[0].Identity = nil
	assert.Equal(t, "ALTER TABLE T ALTER COLUMN ID DROP IDENTITY", Diff(from, to, 4).Statements[0].SQL)
	assert.Contains(t, Diff(from, to, 3).Blocked[0], "DROP IDENTITY доступен с Firebird 4")
}

func TestCreate(t *testing.T) {
	t.Parallel()
	tb := &Table{
		Name:      "New Table",
		Temporary: "DELETE",
		Columns: []Column{
			{Name: "ID", Type: TypeSpec{Name: "BIGINT"}, Identity: &Identity{}, NotNull: true},
			{Name: "AMOUNT", Type: TypeSpec{Name: "NUMERIC", Precision: 15, Scale: 2}, Default: "0", Description: "сумма"},
			{Name: "DOUBLE_AMOUNT", Computed: "AMOUNT * 2"},
			{Name: "NOTE", Type: TypeSpec{Name: "BLOB", SubType: "TEXT"}, Collation: "UNICODE_CI"},
		},
		PrimaryKey: &Key{Name: "PK_NEW", Columns: []string{"ID"}},
		Checks:     []Check{{Condition: "AMOUNT >= 0"}},
		Indices:    []Index{{Name: "IX_AMOUNT", Columns: []string{"AMOUNT"}}},
	}
	p := Diff(nil, tb, 5)
	require.Empty(t, p.Blocked)
	assert.Equal(t, `CREATE GLOBAL TEMPORARY TABLE "New Table" (
    ID BIGINT GENERATED BY DEFAULT AS IDENTITY NOT NULL,
    AMOUNT NUMERIC(15,2) DEFAULT 0,
    DOUBLE_AMOUNT COMPUTED BY (AMOUNT * 2),
    NOTE BLOB SUB_TYPE TEXT COLLATE UNICODE_CI,
    CONSTRAINT PK_NEW PRIMARY KEY (ID),
    CHECK (AMOUNT >= 0)
) ON COMMIT DELETE ROWS`, p.Statements[0].SQL)
	assert.Equal(t, []string{
		`CREATE INDEX IX_AMOUNT ON "New Table" (AMOUNT)`,
		`ALTER INDEX IX_AMOUNT INACTIVE`,
		`COMMENT ON COLUMN "New Table".AMOUNT IS 'сумма'`,
	}, []string{p.Statements[1].SQL, p.Statements[2].SQL, p.Statements[3].SQL})

	p = Diff(nil, &Table{}, 5)
	assert.Contains(t, p.Blocked, "у таблицы нет имени")
	assert.Contains(t, p.Blocked, "в таблице нет ни одного столбца")
}

func TestSame(t *testing.T) {
	t.Parallel()
	a := base()
	b := clonedTable(a)
	assert.True(t, Same(a, b))
	b.Columns[1].Type.Length = 41
	assert.False(t, Same(a, b))
	assert.False(t, Same(a, nil))
	assert.True(t, Same(nil, nil))

	b = clonedTable(a)
	b.Name = "OTHER"
	assert.False(t, Same(a, b))
	assert.Contains(t, Diff(a, b, 5).Blocked, "Firebird не переименовывает таблицы")
}

func TestScript(t *testing.T) {
	t.Parallel()
	p := Plan{Statements: []Statement{{SQL: "A"}, {SQL: "B", Danger: "x"}}}
	assert.Equal(t, "A;\nB;\n", p.Script())
	assert.True(t, p.Dangerous())
	assert.True(t, DropTable("T").Dangerous())
}

func TestDiffDropsSecurity(t *testing.T) {
	t.Parallel()
	from, to := base(), base()
	from.Security = "INVOKER"
	p := Diff(from, to, 4)
	require.Len(t, p.Statements, 1)
	assert.Equal(t, "ALTER TABLE ORDERS DROP SQL SECURITY", p.Statements[0].SQL)
}

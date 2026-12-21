package complete

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// block is the example of issue #82 with the cursor mark left to the test.
const block = `EXECUTE BLOCK (CUST_ID INT = :CUST_ID)
RETURNS (
    BRANCH_NAME DOM$NAME_STANDARD,
    DEBT DOM$AMOUNT
)
AS
DECLARE VARIABLE ID_BRANCH DOM$KEY;
DECLARE C CURSOR FOR (SELECT ID FROM CUSTOMER);
BEGIN
    %s
END`

// subs declares subroutines in a block and opens the body of TWICE.
func subs(tail string) string {
	return `EXECUTE BLOCK RETURNS (R INT) AS
DECLARE X INT;
DECLARE PROCEDURE LOG_IT (MSG VARCHAR(10)) AS BEGIN END
DECLARE FUNCTION TWICE (N INT) RETURNS INT AS
DECLARE T INT;
` + tail
}

func inBlock(body string) string {
	return strings.Replace(block, "%s", body, 1)
}

func TestCompletePSQL(t *testing.T) {
	t.Parallel()
	x := NewIndex(testSchema(), 5)
	vars := []string{"CUST_ID", "BRANCH_NAME", "DEBT", "ID_BRANCH", "C"}

	tests := []struct {
		name    string
		src     string
		trigger string
		first   string
		has     []string
		not     []string
		empty   bool
		insert  map[string]string // label -> insert text
	}{
		{name: "returns type", src: "EXECUTE BLOCK RETURNS (BRANCH_NAME |", first: "DOM$AMOUNT", has: []string{"DOM$KEY", "DOM$NAME_STANDARD", "INTEGER", "VARCHAR", "TYPE OF COLUMN"}, not: []string{"RDB$1", "SELECT", "CUSTOMER"}},
		{name: "returns type prefix", src: "EXECUTE BLOCK RETURNS (A INT, BRANCH_NAME DOM$N|", first: "DOM$NAME_STANDARD"},
		{name: "returns type on space", src: "EXECUTE BLOCK RETURNS (A INT, B |", trigger: " ", has: []string{"DOM$KEY"}},
		{name: "input type", src: "EXECUTE BLOCK (ID |", has: []string{"DOM$KEY", "BIGINT"}},
		{name: "input value is no type", src: "EXECUTE BLOCK (ID INT = |", not: []string{"DOM$KEY"}},
		{name: "declare variable type", src: "EXECUTE BLOCK AS DECLARE VARIABLE A DOM$KEY;\nDECLARE VARIABLE X |", has: []string{"DOM$KEY"}},
		{name: "declare type", src: "EXECUTE BLOCK AS DECLARE X |", has: []string{"DOM$KEY", "INTEGER"}},
		{name: "declare variable name", src: "EXECUTE BLOCK AS DECLARE VARIABLE |", empty: true},
		{name: "type of domains", src: "EXECUTE BLOCK AS DECLARE X TYPE OF |", has: []string{"DOM$KEY"}, not: []string{"INTEGER"}},
		{name: "type of column", src: "EXECUTE BLOCK AS DECLARE X TYPE OF COLUMN |", has: []string{"CUSTOMER"}},
		{name: "procedure params", src: "CREATE OR ALTER PROCEDURE P (A |", has: []string{"DOM$KEY"}},
		{name: "procedure call args are no types", src: "EXECUTE PROCEDURE P_LOG (A |", not: []string{"DOM$KEY"}},
		{name: "function returns", src: "CREATE FUNCTION F (A INT) RETURNS |", has: []string{"DOM$KEY"}},
		{name: "varchar length is no type", src: "EXECUTE BLOCK (A VARCHAR(|", not: []string{"DOM$KEY"}},
		{name: "colon variables", src: inBlock("SELECT ID FROM CUSTOMER WHERE ID = :|;"), has: vars, not: []string{"CITY", "SELECT"}},
		{name: "colon prefix", src: inBlock("SELECT ID FROM CUSTOMER INTO :id_b|;"), first: "id_branch", insert: map[string]string{"id_branch": "id_branch"}},
		{name: "colon trigger", src: inBlock("x = :|"), trigger: ":", has: vars},
		{name: "into variables", src: inBlock("FOR SELECT B.ID FROM CUSTOMER B WHERE B.CITY IS NULL INTO |"), first: "BRANCH_NAME", has: vars, not: []string{"CUSTOMER", "ORDERS"}},
		{name: "into list", src: inBlock("SELECT ID, NAME FROM CUSTOMER INTO :ID_BRANCH, |"), has: vars, not: []string{"CUSTOMER"}},
		{name: "into on space", src: inBlock("SELECT ID FROM CUSTOMER INTO |"), trigger: " ", has: vars},
		{name: "insert into tables", src: inBlock("INSERT INTO |"), has: []string{"CUSTOMER"}, not: []string{"ID_BRANCH"}},
		{name: "where variables with colon", src: inBlock("SELECT ID FROM CUSTOMER C WHERE C.ID = ID_|"), first: "ID_BRANCH", insert: map[string]string{"ID_BRANCH": ":ID_BRANCH"}},
		{name: "where fields still", src: inBlock("SELECT ID FROM CUSTOMER C WHERE |"), has: []string{"C", "CITY", "ID_BRANCH"}},
		{name: "statement start", src: inBlock("|"), has: []string{"SELECT", "ID_BRANCH"}, insert: map[string]string{"ID_BRANCH": "ID_BRANCH"}},
		{name: "assignment", src: inBlock("DEBT = DE|"), first: "DEBT", insert: map[string]string{"DEBT": "DEBT"}},
		{name: "if condition", src: inBlock("IF (ID_BRANCH > 0 AND |"), has: vars, insert: map[string]string{"DEBT": "DEBT"}},
		{name: "after then", src: inBlock("IF (1 = 1) THEN DEBT = |"), insert: map[string]string{"DEBT": "DEBT"}},
		{name: "case in select", src: inBlock("SELECT CASE WHEN C.ID = 1 THEN | END FROM CUSTOMER C INTO :DEBT;"), has: []string{"CITY"}, insert: map[string]string{"DEBT": ":DEBT"}},
		{name: "after do", src: inBlock("FOR SELECT ID FROM CUSTOMER INTO :ID_BRANCH DO BEGIN DEBT = |"), insert: map[string]string{"DEBT": "DEBT"}},
		{name: "alias fields in body", src: inBlock("FOR SELECT B.| FROM CUSTOMER B INTO :ID_BRANCH DO SUSPEND;"), has: []string{"CITY"}, not: []string{"DEBT"}},
		{name: "procedure body", src: "CREATE PROCEDURE P (A INT) RETURNS (B INT) AS DECLARE V INT; BEGIN B = |", has: []string{"A", "B", "V"}},
		{name: "trigger body", src: "CREATE TRIGGER T FOR CUSTOMER AS DECLARE V INT; BEGIN NEW.CITY = |", has: []string{"V", "NEW"}},
		{name: "subroutine variables", src: subs("BEGIN T = |"), has: []string{"N", "T"}, not: []string{"R", "X"}},
		{name: "subroutine param type", src: "EXECUTE BLOCK AS DECLARE FUNCTION F (N |", has: []string{"DOM$KEY"}},
		{name: "subroutine returns type", src: "EXECUTE BLOCK AS DECLARE FUNCTION F (N INT) RETURNS |", has: []string{"DOM$KEY"}},
		{name: "main sees subroutines", src: subs("BEGIN T = 1; END BEGIN R = TW|"), first: "TWICE", insert: map[string]string{"TWICE": "TWICE(${1:N})"}, not: []string{"N", "T"}},
		{name: "main variables after subroutine", src: subs("BEGIN T = 1; END BEGIN R = |"), has: []string{"R", "X", "TWICE"}, not: []string{"N", "T"}},
		{name: "local procedure call", src: subs("BEGIN T = 1; END BEGIN EXECUTE PROCEDURE |"), has: []string{"LOG_IT", "P_LOG"}},
		{name: "local procedure in from", src: subs("BEGIN T = 1; END BEGIN SELECT * FROM |"), has: []string{"LOG_IT", "CUSTOMER"}},
		{name: "local function in sql", src: subs("BEGIN T = 1; END BEGIN SELECT ID FROM CUSTOMER WHERE ID = TW|"), first: "TWICE"},
		{name: "package body routine", src: "CREATE PACKAGE BODY PK AS BEGIN PROCEDURE P1 (A INT) AS DECLARE V INT; BEGIN V = | END FUNCTION F1 RETURNS INT AS BEGIN RETURN 1; END END", has: []string{"A", "V", "F1"}, not: []string{"P1"}},
		{name: "package body sibling", src: "CREATE PACKAGE BODY PK AS BEGIN FUNCTION F1 (Q INT) RETURNS INT AS BEGIN RETURN 1; END PROCEDURE P1 AS BEGIN EXECUTE PROCEDURE |", has: []string{"P1"}},
		{name: "header parameter is not a variable", src: "EXECUTE BLOCK (A INT = :|) AS BEGIN END", empty: true},
		{name: "plain query parameter", src: "select * from customer where id = :|", trigger: ":", empty: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			src := tt.src
			if !strings.Contains(src, "|") {
				src += "|"
			}
			r := run(t, x, src, tt.trigger)
			got := labels(r)
			if tt.empty {
				assert.Empty(t, got)
				return
			}
			require.NotEmpty(t, got)
			if tt.first != "" {
				assert.Equal(t, tt.first, got[0], "%v", got)
			}
			for _, h := range tt.has {
				assert.Contains(t, got, h)
			}
			for _, n := range tt.not {
				assert.NotContains(t, got, n)
			}
			for label, ins := range tt.insert {
				found := false
				for _, it := range r.Items {
					if it.Label == label {
						assert.Equal(t, ins, it.Insert, label)
						found = true
					}
				}
				assert.True(t, found, "%s not offered: %v", label, got)
			}
		})
	}
}

func TestScanRoutines(t *testing.T) {
	t.Parallel()
	vars := func(src string) []variable {
		rs := scanRoutines(meaningful(sqlparse.Lex(src)))
		require.NotEmpty(t, rs)
		out := rs[0].vars
		for i := range out {
			out[i].at = 0
		}
		return out
	}
	assert.Equal(t, []variable{
		{name: "CUST_ID", typ: "INT", kind: varInput},
		{name: "BRANCH_NAME", typ: "DOM$NAME_STANDARD", kind: varOutput},
		{name: "DEBT", typ: "DOM$AMOUNT", kind: varOutput},
		{name: "ID_BRANCH", typ: "DOM$KEY", kind: varLocal},
		{name: "C", kind: varCursor},
	}, vars(inBlock("SUSPEND;")))
	assert.Equal(t, []variable{
		{name: "A", typ: "VARCHAR(10)", kind: varInput},
		{name: "B", typ: "NUMERIC(10, 2)", kind: varInput},
		{name: "C", typ: "TYPE OF COLUMN CUSTOMER.CITY", kind: varInput},
	}, vars(`create procedure p (a varchar(10) = 'x', b numeric(10, 2) not null, c type of column customer.city) as begin end`))
	assert.Empty(t, scanRoutines(meaningful(sqlparse.Lex("select * from customer"))))
}

func TestScanSubroutines(t *testing.T) {
	t.Parallel()
	src := `EXECUTE BLOCK RETURNS (R INT) AS
DECLARE X INT;
DECLARE FUNCTION TWICE (N INT) RETURNS INT AS
  DECLARE T INT;
BEGIN
  T = CASE WHEN N > 0 THEN N ELSE 0 END;
  RETURN T * 2;
END
DECLARE PROCEDURE FWD (A INT);
BEGIN
  R = TWICE(X);
END`
	rs := scanRoutines(meaningful(sqlparse.Lex(src)))
	require.Len(t, rs, 3)
	main, twice, fwd := rs[0], rs[1], rs[2]
	assert.Equal(t, []string{"R", "X"}, names(main.vars))
	assert.Equal(t, len(src), main.end)
	assert.Equal(t, "TWICE", twice.name)
	assert.Equal(t, KindFunction, twice.kind)
	assert.True(t, twice.local)
	assert.Equal(t, []string{"N", "T"}, names(twice.vars))
	assert.Equal(t, "(N INT) RETURNS INT", twice.sig)
	assert.Equal(t, strings.Index(src, "END\nDECLARE PROCEDURE")+3, twice.end)
	assert.Equal(t, "FWD", fwd.name)
	assert.Equal(t, -1, fwd.body)

	pkg := `CREATE PACKAGE BODY PK AS BEGIN
  PROCEDURE P1 (A INT) AS BEGIN END
  FUNCTION F1 RETURNS INT AS DECLARE V INT; BEGIN RETURN V; END
END`
	rs = scanRoutines(meaningful(sqlparse.Lex(pkg)))
	require.Len(t, rs, 2)
	assert.Equal(t, "P1", rs[0].name)
	assert.Equal(t, []string{"A"}, names(rs[0].vars))
	assert.Equal(t, KindFunction, rs[1].kind)
	assert.Equal(t, []string{"V"}, names(rs[1].vars))
}

func names(vs []variable) []string {
	out := make([]string, len(vs))
	for i, v := range vs {
		out[i] = v.name
	}
	return out
}

func TestHoverPSQL(t *testing.T) {
	t.Parallel()
	x := NewIndex(testSchema(), 5)
	sub := subs("BEGIN T = N; RETURN T; END BEGIN R = TWICE(X); END")
	tests := []struct {
		name string
		src  string
		want []string // fragments; nil: no hover
	}{
		{"colon variable", inBlock("SELECT ID FROM CUSTOMER INTO :ID_BR|ANCH;"), []string{"переменная **ID_BRANCH** `DOM$KEY`", "домен **DOM$KEY** `INTEGER`"}},
		{"output parameter", inBlock("DE|BT = 1;"), []string{"выходной параметр **DEBT** `DOM$AMOUNT`"}},
		{"input parameter", inBlock("DEBT = CUST|_ID;"), []string{"параметр **CUST_ID** `INT`"}},
		{"cursor", inBlock("OPEN |C;"), []string{"курсор **C**"}},
		{"declaration itself", strings.Replace(block, "ID_BRANCH DOM", "ID_BR|ANCH DOM", 1), []string{"переменная **ID_BRANCH**"}},
		{"field wins in sql", "EXECUTE BLOCK RETURNS (CITY INT) AS BEGIN SELECT CI|TY FROM CUSTOMER INTO :CITY; END", []string{"**CITY** `VARCHAR(30)`"}},
		{"variable in sql without field", inBlock("SELECT ID FROM CUSTOMER WHERE ID = DE|BT INTO :DEBT;"), []string{"выходной параметр **DEBT**"}},
		{"subroutine variable", strings.Replace(sub, "T = N", "T = |N", 1), []string{"параметр **N** `INT`"}},
		{"main does not see subroutine variables", strings.Replace(sub, "TWICE(X)", "TWICE(|N)", 1), nil},
		{"subroutine call", strings.Replace(sub, "TWICE(X)", "TWI|CE(X)", 1), []string{"локальная функция `TWICE(N INT) RETURNS INT`"}},
		{"domain", "EXECUTE BLOCK AS DECLARE X DOM$A|MOUNT; BEGIN END", []string{"домен **DOM$AMOUNT** `DOUBLE PRECISION`"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			text, off := at(tt.src)
			got, ok := x.Hover(text, off)
			if tt.want == nil {
				assert.False(t, ok, got)
				return
			}
			require.True(t, ok)
			for _, w := range tt.want {
				assert.Contains(t, got, w)
			}
		})
	}
}

func TestDefinitionPSQL(t *testing.T) {
	t.Parallel()
	x := NewIndex(testSchema(), 5)
	sub := subs("BEGIN T = N; RETURN T; END BEGIN R = TWICE(X); END")
	tests := []struct {
		name string
		src  string
		decl string // the text the definition points at; "" for an object
		want Definition
	}{
		{"variable", inBlock("SELECT ID FROM CUSTOMER INTO :ID_BR|ANCH;"), "ID_BRANCH DOM$KEY;", Definition{Kind: KindLocal, Name: "ID_BRANCH"}},
		{"parameter", inBlock("DEBT = CUST|_ID;"), "CUST_ID INT", Definition{Kind: KindLocal, Name: "CUST_ID"}},
		{"subroutine", strings.Replace(sub, "TWICE(X)", "TWI|CE(X)", 1), "TWICE (N", Definition{Kind: KindLocal, Name: "TWICE"}},
		{"domain", "EXECUTE BLOCK AS DECLARE X DOM$A|MOUNT; BEGIN END", "", Definition{Kind: KindDomain, Name: "DOM$AMOUNT"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			text, off := at(tt.src)
			got, ok := x.Definition(text, off)
			require.True(t, ok)
			if tt.decl != "" {
				tt.want.Offset = strings.Index(text, tt.decl)
			}
			assert.Equal(t, tt.want, got)
		})
	}
}

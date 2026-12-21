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
		{name: "declare variable type", src: inBlock("") + "\nDECLARE VARIABLE X |", has: []string{"DOM$KEY"}},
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

func TestScanPSQL(t *testing.T) {
	t.Parallel()
	src := inBlock("SUSPEND;")
	sc := scanScope(meaningful(sqlparse.Lex(src)))
	assert.Equal(t, []variable{
		{name: "CUST_ID", typ: "INT", kind: varInput},
		{name: "BRANCH_NAME", typ: "DOM$NAME_STANDARD", kind: varOutput},
		{name: "DEBT", typ: "DOM$AMOUNT", kind: varOutput},
		{name: "ID_BRANCH", typ: "DOM$KEY", kind: varLocal},
		{name: "C", kind: varCursor},
	}, sc.vars)
	assert.Positive(t, sc.body)

	sc = scanScope(meaningful(sqlparse.Lex(`create procedure p (a varchar(10) = 'x', b numeric(10, 2) not null, c type of column customer.city) as begin end`)))
	assert.Equal(t, []variable{
		{name: "A", typ: "VARCHAR(10)", kind: varInput},
		{name: "B", typ: "NUMERIC(10, 2)", kind: varInput},
		{name: "C", typ: "TYPE OF COLUMN CUSTOMER.CITY", kind: varInput},
	}, sc.vars)

	sc = scanScope(meaningful(sqlparse.Lex("select * from customer")))
	assert.Empty(t, sc.vars)
	assert.Equal(t, -1, sc.body)
}

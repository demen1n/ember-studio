package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/fbtypes"
	"github.com/demen1n/ember-studio/internal/meta"
	"github.com/demen1n/ember-studio/internal/sqlparse"
)

func callSchema() *meta.Schema {
	param := func(name string, code int, def string) *meta.Param {
		return &meta.Param{Name: name, Type: meta.DataType{Type: fbtypes.Type{Code: code, Length: 20, CharLength: 20}}, Default: def}
	}
	id := param("ID", fbtypes.CodeInteger, "")
	id.NotNull, id.Domain = true, "D_ID"
	return &meta.Schema{Procedures: []*meta.Procedure{
		{Name: "P_DAY", Kind: meta.ProcedureSelectable, Inputs: []*meta.Param{param("D", fbtypes.CodeDate, "'NOW'")}},
		{Name: "P_NONE", Kind: meta.ProcedureExecutable},
		{Name: "P_ROWS", Kind: meta.ProcedureSelectable, Inputs: []*meta.Param{
			param("my id", fbtypes.CodeInteger, "-5"),
			param("D", fbtypes.CodeDate, "CURRENT_DATE -- today"),
		}},
		{Name: "P_RUN", Kind: meta.ProcedureExecutable, Inputs: []*meta.Param{id, param("NOTE", fbtypes.CodeVarchar, "'it''s'")}},
	}}
}

func TestProcedureCall(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]Call{
		"P_NONE": {SQL: "EXECUTE PROCEDURE P_NONE"},
		"P_RUN": {Asks: true, SQL: "EXECUTE PROCEDURE P_RUN(\n" +
			"  :ID, -- INTEGER (D_ID) NOT NULL\n  :NOTE -- VARCHAR(20) = 'it''s'\n)"},
		"P_ROWS": {Asks: true, SQL: "SELECT * FROM P_ROWS(\n" +
			"  :_1, -- my id INTEGER = -5\n  CURRENT_DATE -- D DATE = CURRENT_DATE -- today\n)"},
		"P_DAY": {SQL: "SELECT * FROM P_DAY(\n  'NOW' -- D DATE = 'NOW'\n)"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := callSchema()
			p, ok := s.Procedure(name)
			require.True(t, ok)
			got := procedureCall(s, p)
			assert.Equal(t, want, got)
			assert.Equal(t, want.Asks, len(sqlparse.Prepare(got.SQL).Params) > 0)
		})
	}
}

func TestParamHints(t *testing.T) {
	t.Parallel()
	const id = "ID=INTEGER (D_ID) NOT NULL"
	for _, tt := range []struct {
		name, sql string
		want      map[string]string
	}{
		{"parentheses", "execute procedure p_run(:a, :b)", map[string]string{"A": id, "B": "NOTE=VARCHAR(20)"}},
		{"no parentheses", "EXECUTE PROCEDURE P_RUN ?, ?", map[string]string{"1": id, "2": "NOTE=VARCHAR(20)"}},
		{"numbers count from the start", "SELECT ? FROM P_ROWS(?, 1)", map[string]string{"2": "my id=INTEGER"}},
		{"join", "SELECT * FROM T JOIN P_DAY(:D) ON 1=1", map[string]string{"D": "D=DATE"}},
		{"nested brackets", "SELECT * FROM P_ROWS(F(1, :X), :D)", map[string]string{"D": "D=DATE"}},
		{"an expression", "SELECT * FROM P_ROWS(:X + 1, :D)", map[string]string{"D": "D=DATE"}},
		{"after the call", "SELECT * FROM P_DAY(:D) WHERE X IN (:E, :F)", map[string]string{"D": "D=DATE"}},
		{"too many arguments", "SELECT * FROM P_DAY(:D, :E)", map[string]string{"D": "D=DATE"}},
		{"unknown", "SELECT * FROM NOPE(:D)", map[string]string{}},
		{"packaged", "EXECUTE PROCEDURE PK.P_RUN(:A)", map[string]string{}},
		{"block", "EXECUTE BLOCK AS BEGIN EXECUTE PROCEDURE P_RUN(:A, :B); END", map[string]string{}},
		{"cut", "EXECUTE PROCEDURE", map[string]string{}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := map[string]string{}
			for _, h := range paramHints(callSchema(), tt.sql) {
				got[h.Param] = h.Name + "=" + h.Type
			}
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestLiteral(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		def  string
		code int
		want any // nil when it is not a literal
	}{
		{"", fbtypes.CodeInteger, nil},
		{"5", fbtypes.CodeInteger, "5"},
		{"- 1.50", fbtypes.CodeInteger, "-1.50"},
		{"0x1F", fbtypes.CodeInteger, nil},
		{"null", fbtypes.CodeInteger, "<null>"},
		{"true", fbtypes.CodeBoolean, "TRUE"},
		{"''", fbtypes.CodeVarchar, ""},
		{"'a''b'", fbtypes.CodeVarchar, "a'b"},
		{"'NOW'", fbtypes.CodeDate, nil},
		{"x'41'", fbtypes.CodeVarchar, nil},
		{"CURRENT_USER", fbtypes.CodeVarchar, nil},
		{"1 + 1", fbtypes.CodeInteger, nil},
	} {
		t.Run(tt.def, func(t *testing.T) {
			t.Parallel()
			p := &meta.Param{Default: tt.def, Type: meta.DataType{Type: fbtypes.Type{Code: tt.code}}}
			v, ok := literal(p)
			assert.Equal(t, tt.want != nil, ok)
			switch {
			case !ok:
			case v == nil:
				assert.Equal(t, tt.want, "<null>")
			default:
				assert.Equal(t, tt.want, *v)
			}
		})
	}
}

package complete

import (
	"github.com/demen1n/ember-studio/internal/fbtypes"
	"github.com/demen1n/ember-studio/internal/meta"
)

func typ(code, length int) meta.DataType {
	return meta.DataType{Type: fbtypes.Type{Code: code, Length: length, CharLength: length}}
}

func fld(name string, code, length int) *meta.Field {
	return &meta.Field{Name: name, Type: typ(code, length)}
}

func prm(name string, code int) *meta.Param {
	return &meta.Param{Name: name, Type: typ(code, 0)}
}

// testSchema is a small database for completion tests.
func testSchema() *meta.Schema {
	logIt := &meta.Procedure{Name: "LOG_IT", Package: "PK_UTIL", Kind: meta.ProcedureExecutable, Inputs: []*meta.Param{prm("MSG", fbtypes.CodeVarchar)}}
	answer := &meta.Function{Name: "ANSWER", Package: "PK_UTIL", Returns: prm("", fbtypes.CodeInteger)}
	secret := &meta.Function{Name: "SECRET", Package: "PK_UTIL", Private: true, Returns: prm("", fbtypes.CodeInteger)}
	return &meta.Schema{
		Tables: []*meta.Table{
			{Name: "CUSTOMER", Description: "клиенты", Fields: []*meta.Field{
				{Name: "ID", Type: typ(fbtypes.CodeInteger, 4), NotNull: true},
				fld("NAME", fbtypes.CodeVarchar, 40), fld("CITY", fbtypes.CodeVarchar, 30),
			}},
			{Name: "Mixed Case", Fields: []*meta.Field{fld("Val", fbtypes.CodeInteger, 4)}},
			{Name: "ORDERS", Fields: []*meta.Field{
				fld("ID", fbtypes.CodeInteger, 4), fld("CUSTOMER_ID", fbtypes.CodeInteger, 4),
				fld("TOTAL", fbtypes.CodeDouble, 8), fld("CREATED", fbtypes.CodeDate, 4),
			}},
			{Name: "ORDER_LINE", Fields: []*meta.Field{fld("ID", fbtypes.CodeInteger, 4), fld("ORDER_ID", fbtypes.CodeInteger, 4), fld("QTY", fbtypes.CodeInteger, 4)}},
			{Name: "RDB$RELATIONS", System: true, Fields: []*meta.Field{fld("RDB$RELATION_NAME", fbtypes.CodeChar, 63)}},
		},
		Views: []*meta.View{{Name: "V_CUSTOMER", Fields: []*meta.Field{fld("ID", fbtypes.CodeInteger, 4), fld("NAME", fbtypes.CodeVarchar, 40)}}},
		Procedures: []*meta.Procedure{
			{Name: "P_LOG", Kind: meta.ProcedureExecutable, Inputs: []*meta.Param{prm("MSG", fbtypes.CodeVarchar)}},
			{
				Name: "P_ORDERS", Kind: meta.ProcedureSelectable,
				Inputs:  []*meta.Param{prm("CUST_ID", fbtypes.CodeInteger)},
				Outputs: []*meta.Param{prm("ORDER_ID", fbtypes.CodeInteger), prm("TOTAL", fbtypes.CodeDouble)},
			},
		},
		Functions: []*meta.Function{{Name: "F_TAX", Inputs: []*meta.Param{prm("AMOUNT", fbtypes.CodeDouble)}, Returns: prm("", fbtypes.CodeDouble)}},
		Packages: []*meta.Package{{
			Name: "PK_UTIL", Procedures: []*meta.Procedure{logIt}, Functions: []*meta.Function{answer, secret},
		}},
		Generators: []*meta.Generator{{Name: "GEN_ORDERS"}, {Name: "RDB$1", System: true}},
		Exceptions: []*meta.Exception{{Name: "E_BAD_ORDER", Message: "bad order"}},
		Domains: []*meta.Domain{
			{Name: "DOM$KEY", Type: typ(fbtypes.CodeInteger, 4)},
			{Name: "DOM$AMOUNT", Type: typ(fbtypes.CodeDouble, 8)},
			{Name: "DOM$NAME_STANDARD", Type: typ(fbtypes.CodeVarchar, 100)},
			{Name: "RDB$1", System: true, Type: typ(fbtypes.CodeInteger, 4)},
		},
	}
}

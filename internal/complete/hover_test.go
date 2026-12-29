package complete

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func at(src string) (string, int) {
	i := strings.Index(src, "|")
	return src[:i] + src[i+1:], i
}

func TestHover(t *testing.T) {
	t.Parallel()
	x := NewIndex(testSchema(), 5)
	tests := []struct {
		name string
		src  string
		want []string // fragments
	}{
		{"qualified field", "select c.ci|ty from customer c", []string{"**CITY** `VARCHAR(30)`", "таблица CUSTOMER"}},
		{"unqualified field", "select ci|ty from customer", []string{"**CITY**"}},
		{"not null field", "select c.i|d from customer c", []string{"NOT NULL"}},
		{"alias", "select | c.id from customer c", nil},
		{"alias name", "select c|.id from customer c", []string{"алиас **C** → CUSTOMER", "- CITY"}},
		{"relation", "select * from custo|mer", []string{"таблица **CUSTOMER**", "клиенты", "- NAME `VARCHAR(40)`"}},
		{"procedure", "execute procedure p_l|og 'x'", []string{"процедура `P_LOG(MSG VARCHAR(0))`"}},
		{"selectable procedure", "select * from p_or|ders(1)", []string{"RETURNS (ORDER_ID INTEGER"}},
		{"packaged function", "select pk_util.ans|wer() from rdb$database", []string{"функция `PK_UTIL.ANSWER() RETURNS INTEGER`"}},
		{"user function", "select f_t|ax(1) from rdb$database", []string{"F_TAX(AMOUNT DOUBLE PRECISION)"}},
		{"builtin", "select coal|esce(1, 2) from rdb$database", []string{"COALESCE(value, value, ...)"}},
		{"generator", "select gen_id(gen_or|ders, 1) from rdb$database", []string{"генератор **GEN_ORDERS**"}},
		{"exception", "exception e_bad|_order", []string{"bad order"}},
		{"trigger new", "create trigger t for customer before insert as begin new.na|me = 1; end", []string{"**NAME**"}},
		{"package", "execute procedure pk_ut|il.log_it('x')", []string{"пакет **PK_UTIL**: процедур 1, функций 2"}},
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

func TestDefinition(t *testing.T) {
	t.Parallel()
	x := NewIndex(testSchema(), 5)
	tests := []struct {
		src  string
		want Definition
		ok   bool
	}{
		{"select * from custo|mer", Definition{Kind: KindTable, Name: "CUSTOMER"}, true},
		{"select c|.id from v_customer c", Definition{Kind: KindView, Name: "V_CUSTOMER"}, true},
		{"select c.ci|ty from customer c", Definition{Kind: KindTable, Name: "CUSTOMER"}, true},
		{"select * from p_ord|ers(1)", Definition{Kind: KindProcedure, Name: "P_ORDERS"}, true},
		{"execute procedure pk_util.log|_it('x')", Definition{Kind: KindPackage, Name: "PK_UTIL", Member: "LOG_IT", MemberKind: KindProcedure}, true},
		{"execute procedure pk_u|til.log_it('x')", Definition{Kind: KindPackage, Name: "PK_UTIL"}, true},
		{"select gen_id(gen_ord|ers, 1) from rdb$database", Definition{Kind: KindGenerator, Name: "GEN_ORDERS"}, true},
		{"select coal|esce(1, 2) from rdb$database", Definition{}, false},
		{"select 'custo|mer' from rdb$database", Definition{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.src, func(t *testing.T) {
			t.Parallel()
			text, off := at(tt.src)
			got, ok := x.Definition(text, off)
			assert.Equal(t, tt.ok, ok)
			assert.Equal(t, tt.want, got)
		})
	}
}

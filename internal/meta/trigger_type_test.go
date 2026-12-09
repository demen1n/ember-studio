package meta

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Values read from RDB$TRIGGERS on Firebird 5.0 for the declared triggers.
func TestDecodeTriggerTypeObserved(t *testing.T) {
	t.Parallel()

	tests := []struct {
		value int64
		want  string
		kind  TriggerKind
	}{
		{value: 1, want: "BEFORE INSERT", kind: TriggerDML},
		{value: 6, want: "AFTER DELETE", kind: TriggerDML},
		{value: 17, want: "BEFORE INSERT OR UPDATE", kind: TriggerDML},
		{value: 114, want: "AFTER INSERT OR UPDATE OR DELETE", kind: TriggerDML},
		{value: 8192, want: "ON CONNECT", kind: TriggerDB},
		{value: 8196, want: "ON TRANSACTION ROLLBACK", kind: TriggerDB},
		{value: 16450, want: "BEFORE CREATE TABLE OR DROP PROCEDURE", kind: TriggerDDL},
		{value: 9223372036854767615, want: "AFTER ANY DDL STATEMENT", kind: TriggerDDL},
		{value: 9223372036854767614, want: "BEFORE ANY DDL STATEMENT", kind: TriggerDDL},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			t.Parallel()

			got, ok := DecodeTriggerType(tt.value)
			require.True(t, ok)
			assert.Equal(t, tt.kind, got.Kind)
			assert.Equal(t, tt.want, got.SQL())
		})
	}
}

// encodeDML is the inverse of the Firebird layout: v + 1 = phase + sum(e_i << (2i - 1)).
func encodeDML(after bool, events []int64) int64 {
	v := int64(-1)
	if after {
		v++
	}
	for i, e := range events {
		v += e << (2*(i+1) - 1)
	}
	return v
}

func TestDecodeTriggerTypeAllDML(t *testing.T) {
	t.Parallel()

	var orders [][]int64
	for a := int64(1); a <= 3; a++ {
		orders = append(orders, []int64{a})
		for b := int64(1); b <= 3; b++ {
			if b == a {
				continue
			}
			orders = append(orders, []int64{a, b})
			for c := int64(1); c <= 3; c++ {
				if c != a && c != b {
					orders = append(orders, []int64{a, b, c})
				}
			}
		}
	}
	require.Len(t, orders, 15)

	for _, after := range []bool{false, true} {
		for _, events := range orders {
			names := make([]string, 0, len(events))
			for _, e := range events {
				names = append(names, dmlEvents[e])
			}
			phase := "BEFORE"
			if after {
				phase = "AFTER"
			}
			want := phase + " " + strings.Join(names, " OR ")

			v := encodeDML(after, events)
			t.Run(fmt.Sprintf("%d %s", v, want), func(t *testing.T) {
				t.Parallel()

				got, ok := DecodeTriggerType(v)
				require.True(t, ok)
				assert.Equal(t, TriggerDML, got.Kind)
				assert.Equal(t, want, got.SQL())
			})
		}
	}
}

func TestDecodeTriggerTypeAllDB(t *testing.T) {
	t.Parallel()

	for i, e := range dbEvents {
		got, ok := DecodeTriggerType(typeDB + int64(i))
		require.True(t, ok, e)
		assert.Equal(t, "ON "+e, got.SQL())
	}
}

func TestDecodeTriggerTypeAllDDL(t *testing.T) {
	t.Parallel()

	n := 0
	for bit, e := range ddlEvents {
		if e == "" {
			continue
		}
		n++
		for _, after := range []int64{0, 1} {
			got, ok := DecodeTriggerType(typeDDL | 1<<bit | after)
			require.True(t, ok, e)
			assert.Equal(t, []string{e}, got.Events)
			assert.Equal(t, after == 1, got.Phase == "AFTER")
		}
	}
	assert.Equal(t, 44, n, "every DDL event of Firebird 5.0")
}

func TestDecodeTriggerTypeInvalid(t *testing.T) {
	t.Parallel()

	for _, v := range []int64{0, -1, 115, typeDB + 5, typeDDL, typeDDL | 1<<13, typeDDL | 1<<15, typeDDL | 1<<50} {
		_, ok := DecodeTriggerType(v)
		assert.False(t, ok, "value %d", v)
	}
}

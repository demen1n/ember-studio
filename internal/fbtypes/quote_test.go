package fbtypes

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestQuoteIdent(t *testing.T) {
	t.Parallel()

	tests := []struct {
		in, want string
	}{
		{in: "CUSTOMERS", want: "CUSTOMERS"},
		{in: "T1_ID$X", want: "T1_ID$X"},
		{in: "RDB$RELATIONS", want: "RDB$RELATIONS"},
		{in: "lower", want: `"lower"`},
		{in: "Mixed", want: `"Mixed"`},
		{in: "1ST", want: `"1ST"`},
		{in: "_X", want: `"_X"`},
		{in: "WITH SPACE", want: `"WITH SPACE"`},
		{in: "ТАБЛИЦА", want: `"ТАБЛИЦА"`},
		{in: `A"B`, want: `"A""B"`},
		{in: "USER", want: `"USER"`},
		{in: "VALUE", want: `"VALUE"`},
		{in: "POSITION", want: `"POSITION"`},
		{in: "NAME", want: "NAME"},
		{in: "", want: `""`},
	}

	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, QuoteIdent(tt.in))
		})
	}
}

func TestQuoteString(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "'it''s'", QuoteString("it's"))
	assert.Equal(t, "''", QuoteString(""))
}

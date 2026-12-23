package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFormatSQL(t *testing.T) {
	t.Parallel()
	const text = "-- 😀 все\nselect 1 from a;\ncreate table  t(i int);\nselect 2 from b"
	first := TextEdit{Start: 10, End: 25, Text: "select 1\nfrom a"}
	second := TextEdit{Start: 51, End: 66, Text: "select 2\nfrom b"}
	tests := []struct {
		name       string
		text       string
		start, end int
		want       []TextEdit
	}{
		{"everything", text, 5, 5, []TextEdit{first, second}},
		{"a selection", text, 55, 58, []TextEdit{second}},
		{"only DDL", text, 28, 40, []TextEdit{}},
		{"formatted already", "select 2\nfrom b", 0, 0, []TextEdit{}},
		{"nothing", "", 0, 0, []TextEdit{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, (&App{}).FormatSQL(tt.text, tt.start, tt.end))
		})
	}
}

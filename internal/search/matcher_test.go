package search

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFind(t *testing.T) {
	t.Parallel()
	src := "begin\n  -- id of the abonent\n  select a.ID, b.id_house from t a; /* ID */\n  x = 'Ид';\nend"
	tests := []struct {
		name string
		o    Options
		want [][2]int // line, column
	}{
		{"ignore case", Options{Text: "id"}, [][2]int{{2, 6}, {3, 12}, {3, 18}, {3, 40}}},
		{"case sensitive", Options{Text: "ID", CaseSensitive: true}, [][2]int{{3, 12}, {3, 40}}},
		{"whole words", Options{Text: "id", WholeWords: true}, [][2]int{{2, 6}, {3, 12}, {3, 40}}},
		{"skip comments", Options{Text: "id", SkipComments: true}, [][2]int{{3, 12}, {3, 18}}},
		{"regex", Options{Text: `id_\w+`, Regex: true}, [][2]int{{3, 18}}},
		{"cyrillic ignore case", Options{Text: "ид"}, [][2]int{{4, 8}}},
		{"whole words in a row", Options{Text: "a", WholeWords: true}, [][2]int{{3, 10}, {3, 34}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			m, err := NewMatcher(tt.o)
			require.NoError(t, err)
			var got [][2]int
			for _, h := range m.Find(src) {
				got = append(got, [2]int{h.Line, h.Column})
			}
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestFindHit(t *testing.T) {
	t.Parallel()
	m, err := NewMatcher(Options{Text: "ёж"})
	require.NoError(t, err)
	hits := m.Find("-- 😀 ЁЖик  \r\nx")
	require.Len(t, hits, 1)
	// 😀 is two UTF-16 units: "-- 😀 " is 6 of them.
	assert.Equal(t, Hit{Line: 1, Column: 7, Length: 2, Text: "-- 😀 ЁЖик"}, hits[0])
}

func TestNewMatcherErrors(t *testing.T) {
	t.Parallel()
	_, err := NewMatcher(Options{})
	require.ErrorIs(t, err, ErrEmpty)
	_, err = NewMatcher(Options{Text: "(", Regex: true})
	require.Error(t, err)
	m, err := NewMatcher(Options{Text: "a*", Regex: true})
	require.NoError(t, err)
	assert.Len(t, m.Find("baab"), 1, "empty matches are skipped")
}

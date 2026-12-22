package history

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/meta"
)

func TestSplit(t *testing.T) {
	t.Parallel()

	insert := meta.TriggerType{Kind: meta.TriggerDML, Phase: "BEFORE", Events: []string{"INSERT"}}
	const canonical = "CREATE OR ALTER TRIGGER X FOR CUPS\nACTIVE BEFORE INSERT POSITION 3\nAS\nBEGIN\nEND\n"

	for _, tt := range []struct {
		name string
		text string
		body string // empty: ErrNoForm
		want meta.TriggerForm
	}{
		{"as the editor writes it", canonical, "AS\nBEGIN\nEND\n", meta.TriggerForm{Name: "X", Table: "CUPS", Active: true, Type: insert, Position: 3}},
		{
			"quoted name, CRLF", "create trigger \"My x\" for CUPS\r\ninactive before insert\r\nas begin end", "as begin end",
			meta.TriggerForm{Name: "My x", Table: "CUPS", Type: insert},
		},
		{
			"comment in the body", "CREATE TRIGGER X FOR CUPS BEFORE INSERT\n-- why\nAS BEGIN END", "-- why\nAS BEGIN END",
			meta.TriggerForm{Name: "X", Table: "CUPS", Active: true, Type: insert},
		},
		{
			"no body yet", "CREATE TRIGGER X FOR CUPS BEFORE INSERT\n ", " ",
			meta.TriggerForm{Name: "X", Table: "CUPS", Active: true, Type: insert},
		},
		{name: "comment first", text: "-- mine\n" + canonical},
		{name: "comment in the header", text: "CREATE TRIGGER X /* a */ FOR CUPS BEFORE INSERT AS BEGIN END"},
		{name: "alter", text: "ALTER TRIGGER X INACTIVE"},
		{name: "other object", text: "CREATE PROCEDURE X AS BEGIN END"},
		{name: "no name", text: "CREATE TRIGGER"},
		{name: "no events", text: "CREATE TRIGGER X FOR CUPS AS BEGIN END"},
		{name: "unknown event", text: "CREATE TRIGGER X FOR CUPS BEFORE INSRT AS BEGIN END"},
		{name: "unknown clause", text: "CREATE TRIGGER X FOR CUPS BEFORE INSERT ^ AS BEGIN END"},
		{name: "empty"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := Split(tt.text)
			if tt.body == "" {
				require.ErrorIs(t, err, ErrNoForm)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.body, got.SQL)
			assert.Equal(t, &tt.want, got.Trigger)
		})
	}

	got, err := Split(canonical)
	require.NoError(t, err)
	assert.Equal(t, canonical, got.Text, "a round trip changes nothing")
}

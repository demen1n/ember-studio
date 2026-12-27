package history

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/meta"
)

func TestTake(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name string
		kind meta.Kind
		part int
		text string
		want string // empty: ErrNotSource
	}{
		{"create", meta.KindProcedure, 0, "create procedure TEA as begin end", "CREATE OR ALTER procedure TEA as begin end"},
		{"line ends", meta.KindProcedure, 0, "CREATE PROCEDURE TEA\r\nAS BEGIN END", "CREATE OR ALTER PROCEDURE TEA\nAS BEGIN END"},
		{"alter, comment", meta.KindFunction, 0, "/* create */ ALTER FUNCTION F", "/* create */ CREATE OR ALTER FUNCTION F"},
		{"create or alter", meta.KindFunction, 0, "CREATE OR ALTER FUNCTION F", "CREATE OR ALTER FUNCTION F"},
		{"view", meta.KindView, 0, "CREATE VIEW V (A) AS\r\nSELECT 1", "CREATE OR ALTER VIEW V (A) AS\nSELECT 1"},
		{"package", meta.KindPackage, 0, "RECREATE PACKAGE P AS", "CREATE OR ALTER PACKAGE P AS"},
		{"package body", meta.KindPackage, 1, "CREATE PACKAGE BODY P AS", "RECREATE PACKAGE BODY P AS"},
		{"body for header", meta.KindPackage, 0, "CREATE PACKAGE BODY P AS", ""},
		{"header for body", meta.KindPackage, 1, "CREATE PACKAGE P AS", ""},
		{"other kind", meta.KindProcedure, 0, "CREATE FUNCTION F", ""},
		{"only a body", meta.KindProcedure, 0, "AS BEGIN END", ""},
		{"empty", meta.KindProcedure, 0, "", ""},
		{"cut", meta.KindProcedure, 0, "CREATE OR", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := Take(&meta.Routine{Kind: tt.kind}, tt.part, tt.text)
			if tt.want == "" {
				require.ErrorIs(t, err, ErrNotSource)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, Source{SQL: tt.want}, got)
		})
	}
}

func TestTakeTrigger(t *testing.T) {
	t.Parallel()

	dml := func(phase string, events ...string) meta.TriggerType {
		return meta.TriggerType{Kind: meta.TriggerDML, Phase: phase, Events: events}
	}
	now := meta.TriggerForm{Name: "X", Table: "CUPS", Type: dml("BEFORE", "INSERT"), Position: 7}

	for _, tt := range []struct {
		name string
		text string
		body string // empty: ErrNotSource
		want meta.TriggerForm
	}{
		{
			"as IBExpert writes it", "CREATE OR ALTER TRIGGER X FOR CUPS\r\nACTIVE BEFORE INSERT OR UPDATE POSITION 3\r\nAS\r\nBEGIN END",
			"AS\nBEGIN END",
			meta.TriggerForm{Name: "X", Table: "CUPS", Active: true, Type: dml("BEFORE", "INSERT", "UPDATE"), Position: 3},
		},
		{
			"standard syntax, quoted table", `create trigger x inactive after delete on "Cups" as begin end`,
			"as begin end",
			meta.TriggerForm{Name: "X", Table: "Cups", Type: dml("AFTER", "DELETE")},
		},
		{
			"comment before the body", "CREATE TRIGGER X FOR CUPS BEFORE INSERT /* why */ AS BEGIN END",
			"/* why */ AS BEGIN END",
			meta.TriggerForm{Name: "X", Table: "CUPS", Active: true, Type: dml("BEFORE", "INSERT")},
		},
		{
			"database event", "CREATE TRIGGER X ON TRANSACTION START POSITION 1 AS BEGIN END", "AS BEGIN END",
			meta.TriggerForm{Name: "X", Active: true, Position: 1, Type: meta.TriggerType{Kind: meta.TriggerDB, Events: []string{"TRANSACTION START"}}},
		},
		{
			"DDL events", "CREATE TRIGGER X BEFORE CREATE TABLE OR DROP PACKAGE BODY AS BEGIN END", "AS BEGIN END",
			meta.TriggerForm{Name: "X", Active: true, Type: meta.TriggerType{Kind: meta.TriggerDDL, Phase: "BEFORE", Events: []string{"CREATE TABLE", "DROP PACKAGE BODY"}}},
		},
		{
			"any DDL", "CREATE TRIGGER X AFTER ANY DDL STATEMENT SQL SECURITY DEFINER AS BEGIN END", "AS BEGIN END",
			meta.TriggerForm{Name: "X", Active: true, Security: meta.Definer, Type: meta.TriggerType{Kind: meta.TriggerDDL, Phase: "AFTER", Events: []string{}, Any: true}},
		},
		{
			"alter keeps the rest", "ALTER TRIGGER X ACTIVE", "AS BEGIN /* now */ END",
			meta.TriggerForm{Name: "X", Table: "CUPS", Active: true, Type: dml("BEFORE", "INSERT"), Position: 7},
		},
		{name: "unknown security", text: "CREATE TRIGGER X FOR CUPS BEFORE INSERT SQL SECURITY NONE AS BEGIN END"},
		{name: "no body", text: "CREATE TRIGGER X FOR CUPS BEFORE INSERT"},
		{name: "no event", text: "CREATE TRIGGER X FOR CUPS AS BEGIN END"},
		{name: "unknown clause", text: "CREATE TRIGGER X FOR CUPS BEFORE INSERT ^ AS BEGIN END"},
		{name: "cut", text: "CREATE TRIGGER"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			form := now
			r := &meta.Routine{Kind: meta.KindTrigger, Trigger: &form, Parts: []meta.SourcePart{{SQL: "AS BEGIN /* now */ END"}}}
			got, err := Take(r, 0, tt.text)
			if tt.body == "" {
				require.ErrorIs(t, err, ErrNotSource)
				return
			}
			require.NoError(t, err)
			head, err := meta.TriggerHeader(tt.want)
			require.NoError(t, err)
			assert.Equal(t, Source{SQL: tt.body, Trigger: &tt.want, Text: head + tt.body}, got)
			assert.Equal(t, now, form, "the present header is not touched")
		})
	}
}

func TestMerge(t *testing.T) {
	t.Parallel()

	a := []Version{{ID: 3, Time: "2026-01-03"}, {ID: 2, Time: "2026-01-02"}, {ID: 1, Time: "2026-01-01"}}
	b := []Version{{ID: -2, Time: "2026-01-04"}, {ID: -1, Time: "2026-01-02"}}
	merged := Merge(a, b)
	ids := make([]int64, len(merged))
	for i, v := range merged {
		ids[i] = v.ID
	}
	assert.Equal(t, []int64{-2, 3, 2, -1, 1}, ids)
	assert.Empty(t, Merge(nil, nil))
}

func TestCRLF(t *testing.T) {
	t.Parallel()
	assert.Equal(t, "a\r\nb\r\n\r\nc\r\n", crlf("a\nb\r\n\nc\r"))
}

//go:build integration

package api

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/meta"
)

// TestReplacedRoutine: a name in use is found on the server before a compile.
func TestReplacedRoutine(t *testing.T) {
	t.Parallel()
	everywhere(t, "UTF8", func(t *testing.T, app testApp, conn Connection) {
		_, err := app.schema(conn.ID, false) // the cache does not know what comes next
		require.NoError(t, err)
		for _, ddl := range []string{
			"create table goods (id integer)",
			"create procedure taken returns (n integer) as begin n = 41; suspend; end",
			"create function taken_f returns integer as begin return 42; end",
			"create view taken_v as select id from goods",
			"create trigger taken_t for goods before insert as begin new.id = 43; end",
			"create package taken_p as begin procedure x; end",
			"create package body taken_p as begin procedure x as begin end end",
		} {
			execCommit(t, app, conn.ID, ddl)
		}

		text := func(kind meta.Kind, name string, parts ...string) meta.Routine {
			r := meta.Routine{Kind: kind, Name: name}
			for _, p := range parts {
				r.Parts = append(r.Parts, meta.SourcePart{SQL: p})
			}
			return r
		}
		const body = " as begin end"
		tests := []struct {
			name string
			r    meta.Routine
			want string // of the source that would be lost; "" if nothing
		}{
			{"new procedure", text(meta.KindProcedure, "", "create or alter procedure taken"+body), "n = 41"},
			{"renamed in the text", text(meta.KindProcedure, "OTHER", "create or alter procedure taken"+body), "n = 41"},
			{"function", text(meta.KindFunction, "", "create or alter function taken_f returns int as begin return 1; end"), "return 42"},
			{"view", text(meta.KindView, "", "create or alter view taken_v as select 1 x from rdb$database"), "from goods"},
			{"trigger as text", text(meta.KindTrigger, "", "create or alter trigger taken_t for goods before insert"+body), "43"},
			{"another kind in the text", text(meta.KindFunction, "TAKEN", "create or alter procedure taken"+body), "n = 41"},
			{
				"body of another package",
				text(meta.KindPackage, "", "create or alter package free as begin end", "recreate package body taken_p as begin end"),
				"procedure x",
			},
			{"the open object", text(meta.KindProcedure, "TAKEN", "create or alter procedure taken"+body), ""},
			{"free name", text(meta.KindProcedure, "", "create or alter procedure free"+body), ""},
			{"case matters in quotes", text(meta.KindProcedure, "", `create or alter procedure "taken"`+body), ""},
			{"refused by the server", text(meta.KindProcedure, "", "create procedure taken"+body), ""},
			{"a table", text(meta.KindView, "", "create or alter view goods as select 1 x from rdb$database"), ""},
		}
		for _, tt := range tests {
			got, err := app.ReplacedRoutine(conn.ID, tt.r)
			require.NoError(t, err, tt.name)
			if tt.want == "" {
				assert.Nil(t, got, tt.name)
				continue
			}
			if assert.NotNil(t, got, tt.name) {
				var src strings.Builder
				for _, p := range got.Parts {
					src.WriteString(p.SQL)
				}
				assert.Contains(t, src.String(), tt.want, tt.name)
			}
		}

		form := text(meta.KindTrigger, "", "as begin end")
		form.Trigger = &meta.TriggerForm{
			Name: "TAKEN_T", Table: "GOODS", Active: true,
			Type: meta.TriggerType{Kind: meta.TriggerDML, Phase: "BEFORE", Events: []string{"INSERT"}},
		}
		got, err := app.ReplacedRoutine(conn.ID, form)
		require.NoError(t, err)
		require.NotNil(t, got)
		assert.Equal(t, "TAKEN_T", got.Name)

		// The cache holds an older source: the current one is shown.
		execCommit(t, app, conn.ID, "alter procedure taken returns (n integer) as begin n = 77; suspend; end")
		got, err = app.ReplacedRoutine(conn.ID, tests[0].r)
		require.NoError(t, err)
		require.NotNil(t, got)
		assert.Contains(t, got.Parts[0].SQL, "n = 77")
	})
}

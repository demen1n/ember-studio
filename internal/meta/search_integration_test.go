//go:build integration

package meta

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/fb/fbtest"
)

// TestSearchSources: the server returns only sources containing the text,
// in any case, of every kind; a package comes as header and body.
func TestSearchSources(t *testing.T) {
	t.Parallel()

	for _, srv := range fbtest.Servers(t) {
		t.Run(srv.Name, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
			defer cancel()

			conn := fbtest.Open(ctx, t, srv, "UTF8")
			fbtest.Exec(ctx, t, conn,
				`CREATE TABLE T (ID INTEGER, PRICE INTEGER)`,
				`CREATE VIEW V_HIT AS SELECT PRICE /* Цена */ FROM T`,
				`CREATE VIEW V_MISS AS SELECT ID FROM T`,
				`CREATE PROCEDURE P_HIT AS DECLARE x INTEGER; BEGIN SELECT price FROM T INTO :x; END -- цена`,
				`CREATE PROCEDURE P_MISS AS BEGIN END`,
				`CREATE FUNCTION F_HIT RETURNS INTEGER AS BEGIN RETURN (SELECT MAX(PRICE) FROM T); END -- ЦЕНА`,
				`CREATE TRIGGER TR_HIT FOR T BEFORE INSERT AS BEGIN NEW.PRICE = 0; /* цЕНА */ END`,
				`CREATE PACKAGE PK AS BEGIN PROCEDURE P; /* цена */ END`,
				`CREATE PACKAGE BODY PK AS BEGIN PROCEDURE P AS BEGIN END END`,
			)

			search := func(kinds []Kind, needle string) []string {
				t.Helper()
				tx, err := conn.BeginReadOnly(ctx)
				require.NoError(t, err)
				defer func() { _ = tx.Rollback() }()
				var got []string
				require.NoError(t, SearchSources(ctx, tx, kinds, needle, func(s Source) error {
					got = append(got, string(s.Kind)+" "+s.Name+" "+s.Part)
					return nil
				}))
				return got
			}

			all := []Kind{KindProcedure, KindFunction, KindPackage, KindTrigger, KindView}
			assert.ElementsMatch(t, []string{
				"procedure P_HIT ", "function F_HIT ", "package PK header", "package PK body", // the body comes with the header
				"trigger TR_HIT ", "view V_HIT ",
			}, search(all, "цена"))
			assert.Equal(t, []string{"view V_HIT "}, search([]Kind{KindView}, "price"))
			assert.Len(t, search([]Kind{KindProcedure}, ""), 2, "no needle: every source")
		})
	}
}

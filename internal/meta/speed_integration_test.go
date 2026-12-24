//go:build integration && !race

package meta

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/fb/fbtest"
)

// TestLoadThousandTables: metadata of 1000 tables loads in under 3 seconds.
func TestLoadThousandTables(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}

	srv := fbtest.Servers(t)[0]
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()

	conn := fbtest.Open(ctx, t, srv, "UTF8")

	tx, err := conn.BeginTx(ctx)
	require.NoError(t, err)
	for i := range 1000 {
		_, err := tx.ExecContext(ctx, fmt.Sprintf(`CREATE TABLE T%04d (
  ID INTEGER NOT NULL PRIMARY KEY, NAME VARCHAR(100), AMOUNT NUMERIC(15,2), CREATED TIMESTAMP,
  NOTE BLOB SUB_TYPE TEXT, FLAG BOOLEAN, CODE CHAR(10), PARENT_ID INTEGER, QTY SMALLINT, RATE DOUBLE PRECISION)`, i))
		require.NoError(t, err)
	}
	require.NoError(t, tx.Commit())

	tx, err = conn.BeginTx(ctx)
	require.NoError(t, err)
	for i := range 1000 {
		_, err := tx.ExecContext(ctx, fmt.Sprintf(`CREATE INDEX IX_T%04d_NAME ON T%04d (NAME)`, i, i))
		require.NoError(t, err)
	}
	require.NoError(t, tx.Commit())

	start := time.Now()
	s := load(ctx, t, conn)
	elapsed := time.Since(start)

	assert.Len(t, userTables(s.Tables), 1000)
	assert.Less(t, elapsed, 3*time.Second, "metadata load took %s", elapsed)
	t.Logf("loaded 1000 tables in %s", elapsed)
}

//go:build integration

package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestGrants reads the privileges on objects of several kinds.
func TestGrants(t *testing.T) {
	t.Parallel()
	app, conn := connectStand(t)
	for _, sql := range []string{
		"create table goods (id integer not null primary key, name varchar(20), price integer)",
		"create view v_goods as select id from goods",
		"create procedure p as begin end",
		"create role r_read",
		"grant select on goods to role r_read",
		"grant update (name, price) on goods to user ann with grant option",
		"grant select on v_goods to public",
		"grant execute on procedure p to user ann",
	} {
		execCommit(t, app, conn.ID, sql)
	}
	get := func(kind, name string) ObjectGrants {
		g, err := app.Grants(conn.ID, kind, name)
		require.NoError(t, err)
		return g
	}

	goods := get("table", "GOODS")
	require.Len(t, goods.Rows, 2, "without the owner")
	assert.Equal(t, "R_READ", goods.Rows[0].Grantee)
	assert.Equal(t, []string{"UPDATE (NAME, PRICE)"}, goods.Rows[1].Privileges)
	assert.True(t, goods.Rows[1].Option)
	assert.Contains(t, goods.Script, "GRANT SELECT ON GOODS TO ROLE R_READ;")

	assert.Equal(t, "GRANT SELECT ON V_GOODS TO PUBLIC;\n", get("view", "V_GOODS").Script)
	assert.Equal(t, "GRANT EXECUTE ON PROCEDURE P TO USER ANN;\n", get("procedure", "P").Script)
	assert.Empty(t, get("table", "NOPE").Rows)
	_, err := app.Grants(conn.ID, "trigger", "T")
	require.Error(t, err)
}

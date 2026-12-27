package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCreatedName(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct{ sql, want string }{
		{"CREATE OR ALTER PROCEDURE p_x (a int) AS BEGIN END", "P_X"},
		{"recreate function \"Fn\" returns int as begin return 1; end", "Fn"},
		{"-- c\nRECREATE PACKAGE BODY pk AS BEGIN END", "PK"},
		{"/* PROCEDURE no */ create package pk2 as begin end", "PK2"},
		{"create view \"v 1\" (a) as select 1 from trigger_log", "v 1"},
		{"select 1 from rdb$database", ""},
	} {
		got, _ := createdName(tt.sql)
		assert.Equal(t, tt.want, got, tt.sql)
	}
}

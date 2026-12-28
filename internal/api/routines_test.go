package api

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/demen1n/ember-studio/internal/meta"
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

func TestReplacedName(t *testing.T) {
	t.Parallel()
	tests := []struct {
		sql  string
		kind meta.Kind
		name string
	}{
		{"create or alter procedure p as begin end", meta.KindProcedure, "P"},
		{"/* x */ RECREATE FUNCTION \"f\" returns int as begin end", meta.KindFunction, "f"},
		{"recreate package body pk as begin end", meta.KindPackage, "PK"},
		{"alter trigger t inactive", meta.KindTrigger, "T"},
		{"create or alter view v as select 1 x from rdb$database", meta.KindView, "V"},
		{"create procedure p as begin end", "", ""}, // the server refuses a name in use
		{"create or alter procedure", "", ""},
	}
	for _, tt := range tests {
		kind, name, _ := replacedName(tt.sql)
		assert.Equal(t, tt.kind, kind, tt.sql)
		assert.Equal(t, tt.name, name, tt.sql)
	}
}

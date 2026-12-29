package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFindPackageRoutine(t *testing.T) {
	t.Parallel()
	const (
		header = "create or alter package pk as begin procedure p; function f returns int; end"
		body   = "recreate package body pk as begin /* ё😀 */ procedure p as begin end end"
	)
	app := &App{}
	assert.Equal(t, &PartPlace{Part: 1, Start: 54, End: 55}, app.FindPackageRoutine([]string{header, body}, "procedure", "P"))
	assert.Equal(t, &PartPlace{Part: 0, Start: 58, End: 59}, app.FindPackageRoutine([]string{header, body}, "function", "F"), "no body yet")
	assert.Nil(t, app.FindPackageRoutine([]string{header, body}, "function", "P"))
	assert.Nil(t, app.FindPackageRoutine(nil, "function", "F"))
}

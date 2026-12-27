package api

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/demen1n/ember-studio/internal/meta"
)

func TestDropSecurity(t *testing.T) {
	t.Parallel()

	drop := []string{`ALTER TRIGGER "My t" DROP SQL SECURITY`}
	for _, tt := range []struct {
		name   string
		old    meta.Security
		source string
		want   []string
	}{
		{"there was none", "", "CREATE OR ALTER TRIGGER T FOR X BEFORE INSERT AS BEGIN END", nil},
		{"removed", meta.Definer, "CREATE OR ALTER TRIGGER T FOR X BEFORE INSERT AS BEGIN END", drop},
		{"kept", meta.Definer, "create trigger t for x before insert sql security definer as begin end", nil},
		{"only in a comment", meta.Invoker, "/* SECURITY */ CREATE TRIGGER T /* SQL SECURITY */ FOR X BEFORE INSERT AS BEGIN END", drop},
		{"only in the body", meta.Invoker, "CREATE TRIGGER T FOR X BEFORE INSERT AS DECLARE SECURITY INT; BEGIN END", drop},
		{"ALTER names what it changes", meta.Definer, "ALTER TRIGGER T INACTIVE", nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, dropSecurity(tt.old, "My t", tt.source))
		})
	}
}

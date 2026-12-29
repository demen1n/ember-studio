package psql

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFindRoutine(t *testing.T) {
	t.Parallel()
	const header = `create or alter package pk as begin
  procedure p(a integer = cast(1 as integer));
  function f returns integer;
end`
	// The name sought is marked by |.
	tests := []struct {
		name    string
		src     string
		kind    Kind
		find    string
		defined bool
	}{
		{"header", strings.Replace(header, "procedure p", "procedure |p", 1), Procedure, "P", false},
		{"header, function", strings.Replace(header, "function f", "function |f", 1), Function, "F", false},
		{"other kind", header, Function, "P", false},
		{"definition goes before a declaration", `recreate package body pk as begin
  procedure p;
  procedure q as begin execute procedure p; end
  procedure |p as begin end
end`, Procedure, "P", true},
		{"only declared", `recreate package body pk as begin procedure |p; end`, Procedure, "P", false},
		{"not a subroutine", `recreate package body pk as begin
  procedure q as
    declare procedure p as begin end
  begin execute procedure p; end
  procedure |p as begin end
end`, Procedure, "P", true},
		{"not a comment or a string", `recreate package body pk as begin
  -- procedure p as
  procedure q as begin x = 'procedure p as'; end
  procedure |p as begin end
end`, Procedure, "P", true},
		{"after CASE", `recreate package body pk as begin
  procedure q as begin x = case when 1 = 1 then 2 end; end
  procedure |p as begin end
end`, Procedure, "P", true},
		{"quoted", `recreate package body pk as begin procedure p as begin end procedure |"p" as begin end end`, Procedure, "p", true},
		{"external", `recreate package body pk as begin function |f returns integer external name 'x' engine y; end`, Function, "F", true},
		{"what Parse refuses", `recreate package body pk as begin
  procedure q as begin what is this?; end
  procedure |p as begin end
end`, Procedure, "P", true},
		{"unfinished", `recreate package body pk as begin procedure`, Procedure, "P", false},
		{"empty", ``, Procedure, "P", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			want := strings.Index(tt.src, "|")
			at, defined, ok := FindRoutine(strings.Replace(tt.src, "|", "", 1), tt.kind, tt.find)
			assert.Equal(t, want >= 0, ok)
			assert.Equal(t, tt.defined, defined)
			if ok {
				assert.Equal(t, want, at.Start)
			}
		})
	}
}

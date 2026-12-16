package complete

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/demen1n/ember-studio/internal/fbtypes"
	"github.com/demen1n/ember-studio/internal/meta"
)

// Arguments of a legacy UDF have types but no names.
func TestUDFSignature(t *testing.T) {
	t.Parallel()
	f := &meta.Function{
		Name: "U_SEND", Module: "mail",
		Inputs:  []*meta.Param{prm("", fbtypes.CodeInteger), prm("", fbtypes.CodeDouble)},
		Returns: prm("", fbtypes.CodeInteger),
	}
	assert.Equal(t, "(INTEGER, DOUBLE PRECISION) RETURNS INTEGER", funcSignature(f))

	b := &builder{}
	b.routine(0, f.Name, KindFunction, "", f.Inputs)
	assert.Equal(t, "U_SEND(${1:arg1}, ${2:arg2})", b.cands[0].Insert)
}

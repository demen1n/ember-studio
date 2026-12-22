package script

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func FuzzParse(f *testing.F) {
	for _, name := range []string{"extract.sql", "isql.sql"} {
		text, err := os.ReadFile("../../testdata/scripts/" + name) //nolint:gosec // a fixture
		require.NoError(f, err)
		f.Add(string(text))
	}
	for _, s := range []string{"", "set term ^ ;\ncreate procedure p as begin end^\nset term ; ^", "set term", "set term ;;", "^", "commit work;set autoddl off", "'"} {
		f.Add(s)
	}
	f.Fuzz(func(_ *testing.T, src string) {
		_, _, _ = Structure(Parse(src))
	})
}

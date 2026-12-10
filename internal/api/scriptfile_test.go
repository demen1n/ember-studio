package api

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestScriptFileEncodings(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	tests := []struct {
		name     string
		raw      []byte
		encoding string
	}{
		{"utf8", []byte("select 'ё' from t;"), EncodingUTF8},
		{"utf8 bom", append([]byte{0xEF, 0xBB, 0xBF}, "select 'ё' from t;"...), EncodingUTF8BOM},
		{"cp1251", []byte{'s', 'e', 'l', 'e', 'c', 't', ' ', '\'', 0xB8, '\'', ' ', 'f', 'r', 'o', 'm', ' ', 't', ';'}, Encoding1251},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			path := filepath.Join(dir, tt.name+".sql")
			require.NoError(t, os.WriteFile(path, tt.raw, 0o600))
			f, err := readScript(path)
			require.NoError(t, err)
			assert.Equal(t, "select 'ё' from t;", f.Text)
			assert.Equal(t, tt.encoding, f.Encoding)

			// Saved back byte for byte.
			require.NoError(t, writeScript(path, f.Text, f.Encoding))
			raw, err := os.ReadFile(path) //nolint:gosec // test file
			require.NoError(t, err)
			assert.Equal(t, tt.raw, raw)
		})
	}

	err := writeScript(filepath.Join(dir, "x.sql"), "日本", Encoding1251)
	require.ErrorIs(t, err, ErrNotEncodable)
}

package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseBytes(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in   string
		want []byte
	}{
		{"0x00ff", []byte{0, 255}},
		{" 0X00FF ", []byte{0, 255}},
		{"0x", []byte{}},
		{"01020304-0506-0708-090A-0B0C0D0E0F10", []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}},
		{"", nil},
		{"00ff", nil},
		{"0x0", nil},
		{"0xzz", nil},
		{"010203040506-0708-090A-0B0C-0D0E0F10", nil},
		{"привет", nil},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			t.Parallel()
			got, err := parseBytes(tt.in)
			if tt.want == nil {
				require.ErrorIs(t, err, errNotBytes)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

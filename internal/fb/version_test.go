package fb

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseVersion(t *testing.T) {
	t.Parallel()

	tests := []struct {
		in      string
		want    Version
		wantErr bool
	}{
		{in: "5.0.1", want: Version{5, 0, 1}},
		{in: "3.0", want: Version{3, 0, 0}},
		{in: " 4.0.5 ", want: Version{4, 0, 5}},
		{in: "", wantErr: true},
		{in: "5", wantErr: true},
		{in: "5.x", wantErr: true},
		{in: "5.0.1.2", wantErr: true},
		{in: "5.-1", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			t.Parallel()

			got, err := ParseVersion(tt.in)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestVersionAtLeast(t *testing.T) {
	t.Parallel()

	v := Version{Major: 4, Minor: 0, Patch: 5}
	assert.True(t, v.AtLeast(3, 0))
	assert.True(t, v.AtLeast(4, 0))
	assert.False(t, v.AtLeast(4, 1))
	assert.False(t, v.AtLeast(5, 0))
	assert.Equal(t, "4.0.5", v.String())
}

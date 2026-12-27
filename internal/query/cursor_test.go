package query

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHold(t *testing.T) {
	t.Parallel()
	big := make([]byte, 100<<20)
	read := func(keep bool, vals ...[]byte) *cursor {
		c := &cursor{cols: []Column{{Name: "B", Type: "BLOB"}}, blobs: map[cell]any{}, keep: keep}
		for _, v := range vals {
			row := c.encodeRow([]any{v})
			assert.Equal(t, BlobRef{Blob: "binary", Size: len(v)}, row[0], "the row shows in any case")
			c.fetched++
		}
		return c
	}

	c := read(false, big, big, big, big[:1])
	assert.NotNil(t, c.blobs[cell{0, 0}])
	assert.NotNil(t, c.blobs[cell{1, 0}])
	assert.Nil(t, c.blobs[cell{2, 0}], "over the limit")
	assert.NotNil(t, c.blobs[cell{3, 0}], "a small one still fits")
	assert.LessOrEqual(t, c.held, maxHeld)

	d := &Doc{curs: map[string]*cursor{"": c}}
	_, err := d.Blob("", 2, 0)
	assert.ErrorIs(t, err, ErrBlobNotHeld)

	c = read(false, make([]byte, maxHeld+1))
	assert.NotNil(t, c.blobs[cell{0, 0}], "one of any size")

	c = read(true, big, big, big)
	assert.NotNil(t, c.blobs[cell{2, 0}], "kept rows hold it already")
}

func TestFixedPoint(t *testing.T) {
	t.Parallel()
	tests := map[string]string{
		"0E-8":         "0.00000000",
		"1E-7":         "0.0000001",
		"-1.25E-7":     "-0.000000125",
		"1.2345E-16":   "0.00000000000000012345",
		"0.000001":     "0.000001",
		"-12.50":       "-12.50",
		"123456789012": "123456789012",
	}
	for in, want := range tests {
		assert.Equal(t, want, fixedPoint(in), in)
	}
}

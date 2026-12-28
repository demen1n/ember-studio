package api

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestImageURL(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct{ name, data, want string }{
		{"png", "\x89PNG\r\n\x1a\nrest", "data:image/png;base64,"},
		{"jpeg", "\xff\xd8\xff\xe0", "data:image/jpeg;base64,"},
		{"bmp", "BM1234", "data:image/bmp;base64,"},
		{"svg is a document", `<svg xmlns="http://www.w3.org/2000/svg"/>`, ""},
		{"bytes", "\x00\x01\x02", ""},
		{"empty", "", ""},
		{"too big", "BM" + strings.Repeat("x", maxImage), ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := imageURL([]byte(tt.data))
			if tt.want == "" {
				assert.Empty(t, got)
				return
			}
			assert.True(t, strings.HasPrefix(got, tt.want), got[:min(len(got), 40)])
		})
	}
}

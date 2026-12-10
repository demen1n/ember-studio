package fb

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCheckText(t *testing.T) {
	t.Parallel()
	tests := []struct {
		charset, text string
		bad           string // the reported character, "" when the text fits
	}{
		{charset: "WIN1251", text: "чай «Ёж» №5 €"},
		{charset: "win1251", text: "чай ☕", bad: "☕"},
		{charset: "WIN1252", text: "café"},
		{charset: "WIN1252", text: "кафе", bad: "к"},
		{charset: "UTF8", text: "☕ любые символы"},
		{charset: "NONE", text: "☕"},
		{charset: "KOI8R", text: "привет"},
	}
	for _, tt := range tests {
		err := CheckText(tt.charset, tt.text)
		if tt.bad == "" {
			assert.NoError(t, err, tt.text)
			continue
		}
		require.ErrorIs(t, err, ErrUnencodable, tt.text)
		assert.Contains(t, err.Error(), "«"+tt.bad+"»")
	}
}

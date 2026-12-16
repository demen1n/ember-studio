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

func TestDecodeText(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name          string
		in            string
		charsets      []string
		text, charset string
	}{
		{name: "ascii", in: "AS BEGIN END", charsets: []string{"WIN1251"}, text: "AS BEGIN END"},
		{name: "utf8 wins", in: "чай", charsets: []string{"WIN1251"}, text: "чай", charset: "UTF8"},
		{name: "database charset", in: "\xf7\xe0\xe9", charsets: []string{"win1251"}, text: "чай", charset: "WIN1251"},
		{
			name: "connection charset after an unknown one", in: "\xf7\xe0\xe9", charsets: []string{"UTF8", "WIN1251"},
			text: "чай", charset: "WIN1251",
		},
		{name: "nothing fits", in: "a\xf7b", charsets: []string{"UTF8", "NONE"}, text: "a\uFFFDb"},
		{name: "empty"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			text, charset := DecodeText([]byte(tt.in), tt.charsets...)
			assert.Equal(t, tt.text, text)
			assert.Equal(t, tt.charset, charset)
		})
	}
}

func TestEncodeText(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name     string
		text     string
		charsets []string
		want     string
	}{
		{"database charset", "чай", []string{"WIN1251", "UTF8"}, "\xf7\xe0\xe9"},
		{"UTF8 database", "чай", []string{"UTF8", "WIN1251"}, "чай"},
		{"NONE: the connection tells", "чай", []string{"NONE", "win1251"}, "\xf7\xe0\xe9"},
		{"does not fit", "чай ☕", []string{"WIN1251"}, "чай ☕"},
		{"nothing known", "чай", nil, "чай"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := EncodeText(tt.text, tt.charsets...)
			assert.Equal(t, tt.want, string(got))
			back, _ := DecodeText(got, tt.charsets...)
			assert.Equal(t, tt.text, back)
		})
	}
}

package update

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewer(t *testing.T) {
	t.Parallel()

	tests := []struct {
		latest, current string
		want            bool
	}{
		{"v0.14.0", "v0.13.0", true},
		{"v0.13.0", "v0.13.0", false},
		{"v0.13.0", "v0.14.0", false},
		{"v0.13.10", "v0.13.9", true},
		{"v1.0.0", "v0.99.99", true},
		{"v1.0.0", "v1.0.0-rc.1", true},
		{"v0.13.0", "v0.13.1-0.20261229114501-345a2dd0c1f2+dirty", false},
		{"v0.13.1", "v0.13.1-0.20261229114501-345a2dd0c1f2", true},
		{"v1.0.0", "dev", false},
		{"nonsense", "v0.13.0", false},
	}
	for _, tt := range tests {
		t.Run(tt.latest+" "+tt.current, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, Newer(tt.latest, tt.current))
		})
	}
	assert.False(t, Known("dev"))
	assert.True(t, Known("v0.13.0"))
}

func TestLatest(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		status  int
		body    string
		version string
		errText string
	}{
		"release":      {http.StatusOK, `{"tag_name":"v0.14.0","x":1}`, "v0.14.0", ""},
		"limit":        {http.StatusForbidden, `{}`, "", "http status 403"},
		"no version":   {http.StatusOK, `{"tag_name":"../../evil"}`, "", ErrBadAnswer.Error()},
		"a login page": {http.StatusOK, `<html>`, "", "decode"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "ember-studio", r.UserAgent(), "nothing about the user or the build")
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer srv.Close()

			got, err := Latest(t.Context(), srv.Client(), srv.URL)
			if tt.errText != "" {
				require.ErrorContains(t, err, tt.errText)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.version, got)
		})
	}
}

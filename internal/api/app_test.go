package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAppVersion(t *testing.T) {
	t.Parallel()

	assert.NotEmpty(t, New().Version())
}

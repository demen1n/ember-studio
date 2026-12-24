package api

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUserErr(t *testing.T) {
	t.Parallel()

	require.NoError(t, userErr(nil))
	other := errors.New("no such table")
	assert.Same(t, other, userErr(other))

	lost := userErr(fmt.Errorf("used by: read tcp 10.1.2.3:3050: %w", driver.ErrBadConn))
	assert.Equal(t, "Соединение с сервером потеряно", lost.Error())
	assert.ErrorIs(t, lost, driver.ErrBadConn, "the log and the callers see the cause")
}

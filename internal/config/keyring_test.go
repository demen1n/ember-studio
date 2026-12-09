package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zalando/go-keyring"
)

func TestKeyring(t *testing.T) {
	keyring.MockInit() // global: no t.Parallel, never touches the real keyring

	var k Keyring

	_, err := k.Password("p1")
	require.ErrorIs(t, err, ErrNoPassword)

	require.NoError(t, k.SetPassword("p1", "secret"))
	pw, err := k.Password("p1")
	require.NoError(t, err)
	assert.Equal(t, "secret", pw)

	require.NoError(t, k.DeletePassword("p1"))
	require.NoError(t, k.DeletePassword("p1"), "deleting a missing password is fine")

	_, err = k.Password("p1")
	require.ErrorIs(t, err, ErrNoPassword)
}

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

func TestKeyringLegacy(t *testing.T) {
	keyring.MockInit() // global: no t.Parallel, never touches the real keyring

	var k Keyring
	require.NoError(t, keyring.Set(legacyKeyringService, "p1", "old-secret"))

	pw, err := k.Password("p1")
	require.NoError(t, err)
	assert.Equal(t, "old-secret", pw)

	moved, err := keyring.Get(keyringService, "p1")
	require.NoError(t, err, "the password moves to the current service")
	assert.Equal(t, "old-secret", moved)
	_, err = keyring.Get(legacyKeyringService, "p1")
	require.ErrorIs(t, err, keyring.ErrNotFound)

	require.NoError(t, keyring.Set(legacyKeyringService, "p2", "x"))
	require.NoError(t, k.DeletePassword("p2"))
	_, err = keyring.Get(legacyKeyringService, "p2")
	require.ErrorIs(t, err, keyring.ErrNotFound, "delete clears the legacy entry too")
}

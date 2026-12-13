package config

import (
	"errors"
	"fmt"

	"github.com/zalando/go-keyring"
)

// keyringService is the service name passwords are stored under
// (Windows Credential Manager, macOS Keychain, Secret Service).
const keyringService = "ember-studio"

// legacyKeyringService is the service name used before the rename to
// Ember Studio; passwords found there move to keyringService on first read.
const legacyKeyringService = "fbstudio"

// ErrNoPassword is returned when the keyring holds no password for a profile.
var ErrNoPassword = errors.New("no saved password")

// Keyring stores profile passwords in the OS keyring, keyed by profile ID.
type Keyring struct{}

// Password returns the saved password of the profile.
func (Keyring) Password(profileID string) (string, error) {
	pw, err := keyring.Get(keyringService, profileID)
	if errors.Is(err, keyring.ErrNotFound) {
		return legacyPassword(profileID)
	}
	if err != nil {
		return "", fmt.Errorf("read password from keyring: %w", err)
	}
	return pw, nil
}

// legacyPassword reads a password saved under the old service name and moves
// it to the current one. A failed move is not an error: the next read retries.
func legacyPassword(profileID string) (string, error) {
	pw, err := keyring.Get(legacyKeyringService, profileID)
	if errors.Is(err, keyring.ErrNotFound) {
		return "", ErrNoPassword
	}
	if err != nil {
		return "", fmt.Errorf("read password from keyring: %w", err)
	}
	if keyring.Set(keyringService, profileID, pw) == nil {
		_ = keyring.Delete(legacyKeyringService, profileID)
	}
	return pw, nil
}

// SetPassword saves the password of the profile.
func (Keyring) SetPassword(profileID, password string) error {
	if err := keyring.Set(keyringService, profileID, password); err != nil {
		return fmt.Errorf("save password to keyring: %w", err)
	}
	return nil
}

// DeletePassword removes the saved password; a missing one is not an error.
func (Keyring) DeletePassword(profileID string) error {
	for _, service := range []string{keyringService, legacyKeyringService} {
		err := keyring.Delete(service, profileID)
		if err != nil && !errors.Is(err, keyring.ErrNotFound) {
			return fmt.Errorf("delete password from keyring: %w", err)
		}
	}
	return nil
}

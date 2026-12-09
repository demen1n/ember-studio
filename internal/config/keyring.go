package config

import (
	"errors"
	"fmt"

	"github.com/zalando/go-keyring"
)

// keyringService is the service name passwords are stored under
// (Windows Credential Manager, macOS Keychain, Secret Service).
const keyringService = "fbstudio"

// ErrNoPassword is returned when the keyring holds no password for a profile.
var ErrNoPassword = errors.New("no saved password")

// Keyring stores profile passwords in the OS keyring, keyed by profile ID.
type Keyring struct{}

// Password returns the saved password of the profile.
func (Keyring) Password(profileID string) (string, error) {
	pw, err := keyring.Get(keyringService, profileID)
	if errors.Is(err, keyring.ErrNotFound) {
		return "", ErrNoPassword
	}
	if err != nil {
		return "", fmt.Errorf("read password from keyring: %w", err)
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
	err := keyring.Delete(keyringService, profileID)
	if err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return fmt.Errorf("delete password from keyring: %w", err)
	}
	return nil
}

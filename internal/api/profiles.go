package api

import (
	"errors"
	"fmt"

	"github.com/demen1n/ember-studio/internal/config"
)

// Profile is a connection profile as the frontend sees it.
type Profile struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Database string `json:"database"`
	User     string `json:"user"`
	Role     string `json:"role"`
	Charset  string `json:"charset"`
	Env      string `json:"env"` // dev, test or prod
	ReadOnly bool   `json:"readOnly"`
	// RequireCrypt refuses a server that does not encrypt the connection.
	RequireCrypt bool      `json:"requireCrypt"`
	Tx           config.Tx `json:"tx"`
	HasPassword  bool      `json:"hasPassword"`
}

// ProfileInput is a profile being created, edited or tested.
type ProfileInput struct {
	Profile
	// Password replaces the saved one; empty keeps it.
	Password string `json:"password"`
}

// Profiles returns all saved profiles. When their file was not read at the
// start, the first call fails and says so.
func (a *App) Profiles() ([]Profile, error) {
	a.mu.Lock()
	unread := a.unread
	a.unread = nil
	a.mu.Unlock()
	if unread != nil {
		a.log.Error("profiles not read", fileErrAttrs(unread)...)
		return nil, fmt.Errorf("список подключений не прочитан. Испорченный файл сохранён рядом с расширением .bad, "+
			"недоступный остался на месте: %w", unread)
	}
	list := a.profiles.List()
	out := make([]Profile, 0, len(list))
	for _, p := range list {
		out = append(out, a.toProfile(p))
	}
	return out, nil
}

// SaveProfile creates or updates a profile; the password goes to the keyring.
func (a *App) SaveProfile(in ProfileInput) (Profile, error) {
	saved, err := a.profiles.Save(fromProfile(in.Profile))
	if err != nil {
		return Profile{}, err
	}

	if in.Password != "" {
		if err := a.passwords.SetPassword(saved.ID, in.Password); err != nil {
			return Profile{}, err
		}
	}
	return a.toProfile(saved), nil
}

// DeleteProfile removes a profile and its saved password.
func (a *App) DeleteProfile(id string) error {
	if err := a.profiles.Delete(id); err != nil {
		return err
	}
	return a.passwords.DeletePassword(id)
}

// password returns the password typed in the form, else the saved one.
func (a *App) password(profileID, typed string) (string, error) {
	if typed != "" || profileID == "" {
		return typed, nil
	}

	pw, err := a.passwords.Password(profileID)
	if errors.Is(err, config.ErrNoPassword) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("password of profile %s: %w", profileID, err)
	}
	return pw, nil
}

func (a *App) toProfile(p config.Profile) Profile {
	_, err := a.passwords.Password(p.ID)
	return Profile{
		ID:           p.ID,
		Name:         p.Name,
		Host:         p.Host,
		Port:         p.Port,
		Database:     p.Database,
		User:         p.User,
		Role:         p.Role,
		Charset:      p.Charset,
		Env:          string(p.Env),
		ReadOnly:     p.ReadOnly,
		RequireCrypt: p.RequireCrypt,
		Tx:           p.Tx,
		HasPassword:  err == nil,
	}
}

func fromProfile(p Profile) config.Profile {
	return config.Profile{
		ID:           p.ID,
		Name:         p.Name,
		Host:         p.Host,
		Port:         p.Port,
		Database:     p.Database,
		User:         p.User,
		Role:         p.Role,
		Charset:      p.Charset,
		Env:          config.Env(p.Env),
		ReadOnly:     p.ReadOnly,
		RequireCrypt: p.RequireCrypt,
		Tx:           p.Tx,
	}
}

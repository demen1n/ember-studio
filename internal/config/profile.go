// Package config stores connection profiles as JSON in the user config
// directory and their passwords in the OS keyring.
package config

import (
	"errors"
	"fmt"
	"strings"
)

// Env marks how dangerous a connection is. The UI paints prod red and asks
// for confirmation before any DML or DDL.
type Env string

// Environments a profile can be marked with.
const (
	EnvDev  Env = "dev"
	EnvTest Env = "test"
	EnvProd Env = "prod"
)

// Defaults applied by Profile.Normalize.
const (
	DefaultPort    = 3050
	DefaultCharset = "UTF8"
)

// ErrInvalidProfile is wrapped by every validation error of a profile.
var ErrInvalidProfile = errors.New("invalid profile")

// Profile describes how to connect to one database. The password is not part
// of it: it lives in the keyring under the profile ID.
type Profile struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Database string `json:"database"` // path on the server or alias
	User     string `json:"user"`
	Role     string `json:"role,omitempty"`
	Charset  string `json:"charset"`
	Env      Env    `json:"env"`
	ReadOnly bool   `json:"readOnly,omitempty"`
}

// Normalize trims fields and fills in defaults.
func (p *Profile) Normalize() {
	p.Name = strings.TrimSpace(p.Name)
	p.Host = strings.TrimSpace(p.Host)
	p.Database = strings.TrimSpace(p.Database)
	p.User = strings.TrimSpace(p.User)
	p.Role = strings.TrimSpace(p.Role)
	p.Charset = strings.ToUpper(strings.TrimSpace(p.Charset))

	if p.Port == 0 {
		p.Port = DefaultPort
	}
	if p.Charset == "" {
		p.Charset = DefaultCharset
	}
	if p.Env == "" {
		p.Env = EnvDev
	}
}

// Validate reports the first problem found in a normalized profile.
func (p *Profile) Validate() error {
	switch {
	case p.Name == "":
		return fmt.Errorf("%w: name is required", ErrInvalidProfile)
	case p.Host == "":
		return fmt.Errorf("%w: host is required", ErrInvalidProfile)
	case p.Port < 1 || p.Port > 65535:
		return fmt.Errorf("%w: port %d is out of range", ErrInvalidProfile, p.Port)
	case p.Database == "":
		return fmt.Errorf("%w: database is required", ErrInvalidProfile)
	case p.User == "":
		return fmt.Errorf("%w: user is required", ErrInvalidProfile)
	}

	switch p.Env {
	case EnvDev, EnvTest, EnvProd:
		return nil
	default:
		return fmt.Errorf("%w: unknown environment %q", ErrInvalidProfile, p.Env)
	}
}

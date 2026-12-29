package api

import (
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/config"
)

// memPasswords is an in-memory PasswordStore.
type memPasswords struct {
	mu sync.Mutex
	m  map[string]string
}

func (p *memPasswords) Password(id string) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	pw, ok := p.m[id]
	if !ok {
		return "", config.ErrNoPassword
	}
	return pw, nil
}

func (p *memPasswords) SetPassword(id, pw string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.m[id] = pw
	return nil
}

func (p *memPasswords) DeletePassword(id string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.m, id)
	return nil
}

func (p *memPasswords) snapshot() map[string]string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return maps.Clone(p.m)
}

type testApp struct {
	*App
	path      string
	passwords *memPasswords
	logs      *syncBuffer
}

func newTestApp(t *testing.T) testApp {
	t.Helper()

	path := filepath.Join(t.TempDir(), "connections.json")
	store, err := config.Open(path)
	require.NoError(t, err)

	pw := &memPasswords{m: map[string]string{}}
	logs := &syncBuffer{}
	dir := t.TempDir()
	st := Stores{
		Profiles:  store,
		Passwords: pw,
		History:   config.NewHistory(filepath.Join(dir, "history"), 100),
		Versions:  config.NewVersions(filepath.Join(dir, "versions")),
		Drafts:    config.NewDrafts(filepath.Join(dir, "drafts")),
		Settings:  config.NewSettingsFile(filepath.Join(dir, "settings.json")),
	}
	st.Backups = config.NewBackups(dir, st.Profiles, st.Settings, st.History, st.Drafts, st.Versions)
	app := New(st, slog.New(slog.NewTextHandler(logs, &slog.HandlerOptions{Level: slog.LevelDebug})))

	return testApp{App: app, path: path, passwords: pw, logs: logs}
}

func TestAppVersion(t *testing.T) {
	t.Parallel()

	assert.NotEmpty(t, newTestApp(t).Version())
}

func TestSaveProfileKeepsPasswordOutOfFile(t *testing.T) {
	t.Parallel()

	app := newTestApp(t)
	const secret = "Sup3r-secret"

	saved, err := app.SaveProfile(ProfileInput{
		Profile:  Profile{Name: "dev", Host: "localhost", Database: "employee", User: "SYSDBA"},
		Password: secret,
	})
	require.NoError(t, err)
	assert.True(t, saved.HasPassword)
	assert.Equal(t, "dev", saved.Env)
	assert.Equal(t, map[string]string{saved.ID: secret}, app.passwords.snapshot())

	// An empty password on edit keeps the saved one.
	saved.Port = 3051
	_, err = app.SaveProfile(ProfileInput{Profile: saved})
	require.NoError(t, err)
	assert.Equal(t, map[string]string{saved.ID: secret}, app.passwords.snapshot())

	data := readFile(t, app.path)
	assert.Contains(t, data, `"port": 3051`)
	assert.NotContains(t, data, secret)

	require.NoError(t, app.DeleteProfile(saved.ID))
	list, err := app.Profiles()
	require.NoError(t, err)
	assert.Empty(t, list)
	assert.Empty(t, app.passwords.snapshot())
}

func TestSaveProfileInvalid(t *testing.T) {
	t.Parallel()

	app := newTestApp(t)

	_, err := app.SaveProfile(ProfileInput{Profile: Profile{Name: "x"}, Password: "pw"})
	require.ErrorIs(t, err, config.ErrInvalidProfile)
	assert.Empty(t, app.passwords.snapshot(), "no password saved for a rejected profile")
}

func TestConnectFailureDoesNotLogPassword(t *testing.T) {
	t.Parallel()

	app := newTestApp(t)
	const secret = "Sup3r-secret"

	saved, err := app.SaveProfile(ProfileInput{
		// Port 1 on localhost refuses at once: no server is needed.
		Profile:  Profile{Name: "nowhere", Host: "127.0.0.1", Port: 1, Database: "x", User: "SYSDBA"},
		Password: secret,
	})
	require.NoError(t, err)

	_, err = app.Connect(saved.ID, "")
	require.Error(t, err)
	assert.NotContains(t, err.Error(), secret)
	assert.Contains(t, app.logs.String(), "op=conn.open")
	assert.NotContains(t, app.logs.String(), secret)
	assert.NotContains(t, app.logs.String(), "127.0.0.1", "no server address in the log")

	_, err = app.TestConnection(ProfileInput{Profile: saved, Password: "typed-" + secret})
	require.Error(t, err)
	assert.NotContains(t, err.Error(), secret)

	assert.Empty(t, app.Connections())
	require.ErrorIs(t, app.Disconnect("c1"), ErrUnknownConnection)
}

// TestProfilesUnread: the user learns once why the list is empty, then the
// program works on; the log has no path of the file.
func TestProfilesUnread(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "connections.json")
	require.NoError(t, os.WriteFile(path, []byte("{"), 0o600))
	store, unread := config.Open(path)
	require.Error(t, unread)

	logs := &syncBuffer{}
	app := New(Stores{Profiles: store, Unread: unread, Passwords: &memPasswords{m: map[string]string{}}},
		slog.New(slog.NewTextHandler(logs, nil)))
	_, err := app.Profiles()
	require.ErrorContains(t, err, ".bad")
	assert.Contains(t, logs.String(), "profiles not read")
	assert.NotContains(t, logs.String(), "connections.json")

	list, err := app.Profiles()
	require.NoError(t, err)
	assert.Empty(t, list)
}

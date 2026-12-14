package config

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func validProfile() Profile {
	return Profile{Name: "local", Host: "localhost", Database: "employee", User: "SYSDBA"}
}

func TestProfileNormalize(t *testing.T) {
	t.Parallel()

	p := Profile{Name: " local ", Host: " db ", Database: " /data/x.fdb ", User: " sysdba ", Charset: " win1251 "}
	p.Normalize()

	assert.Equal(t, Profile{
		Name: "local", Host: "db", Port: DefaultPort, Database: "/data/x.fdb",
		User: "sysdba", Charset: "WIN1251", Env: EnvDev,
	}, p)
}

func TestProfileValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		modify  func(p *Profile)
		wantErr bool
	}{
		{name: "valid", modify: func(*Profile) {}},
		{name: "prod", modify: func(p *Profile) { p.Env = EnvProd }},
		{name: "no name", modify: func(p *Profile) { p.Name = "" }, wantErr: true},
		{name: "no host", modify: func(p *Profile) { p.Host = "" }, wantErr: true},
		{name: "port too big", modify: func(p *Profile) { p.Port = 70000 }, wantErr: true},
		{name: "negative port", modify: func(p *Profile) { p.Port = -1 }, wantErr: true},
		{name: "no database", modify: func(p *Profile) { p.Database = "" }, wantErr: true},
		{name: "no user", modify: func(p *Profile) { p.User = "" }, wantErr: true},
		{name: "unknown env", modify: func(p *Profile) { p.Env = "stage" }, wantErr: true},
		{name: "snapshot nowait", modify: func(p *Profile) { p.Tx = Tx{Isolation: "snapshot", NoWait: true} }},
		{name: "lock timeouts", modify: func(p *Profile) { p.Tx = Tx{LockTimeout: 10, DDLLockTimeout: 3600} }},
		{name: "unknown isolation", modify: func(p *Profile) { p.Tx.Isolation = "serializable" }, wantErr: true},
		{name: "negative lock timeout", modify: func(p *Profile) { p.Tx.LockTimeout = -1 }, wantErr: true},
		{name: "DDL lock timeout too long", modify: func(p *Profile) { p.Tx.DDLLockTimeout = 3601 }, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			p := validProfile()
			p.Normalize()
			tt.modify(&p)

			err := p.Validate()
			if tt.wantErr {
				require.ErrorIs(t, err, ErrInvalidProfile)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestProfileTxJSON(t *testing.T) {
	t.Parallel()

	var old Profile
	require.NoError(t, json.Unmarshal([]byte(`{"id":"a","name":"x","host":"h","port":3050,"database":"d","user":"u","charset":"UTF8","env":"dev"}`), &old))
	assert.Equal(t, Tx{}, old.Tx, "profiles saved before transaction settings read with the defaults")

	data, err := json.Marshal(validProfile())
	require.NoError(t, err)
	assert.NotContains(t, string(data), `"tx"`, "default settings are not written")

	p := validProfile()
	p.Tx = Tx{Isolation: "snapshot", LockTimeout: 5}
	data, err = json.Marshal(p)
	require.NoError(t, err)
	var back Profile
	require.NoError(t, json.Unmarshal(data, &back))
	assert.Equal(t, p.Tx, back.Tx)
}

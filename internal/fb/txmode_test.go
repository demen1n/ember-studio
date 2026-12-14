package fb

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTxModeString(t *testing.T) {
	t.Parallel()
	tests := []struct {
		m    TxMode
		want string
	}{
		{TxMode{}, "READ COMMITTED RECORD_VERSION WAIT"},
		{TxMode{Isolation: Snapshot, NoWait: true, LockTimeout: time.Second}, "SNAPSHOT NO WAIT"},
		{
			TxMode{Isolation: SnapshotTableStability, LockTimeout: 1500 * time.Millisecond},
			"SNAPSHOT TABLE STABILITY WAIT LOCK TIMEOUT 2",
		},
		{TxMode{Isolation: ReadCommittedReadConsistent}, "READ COMMITTED READ CONSISTENCY WAIT"},
		{TxMode{Isolation: ReadCommittedNoRecVersion}, "READ COMMITTED NO RECORD_VERSION WAIT"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, tt.m.String())
		})
	}
}

func TestTxModeCheck(t *testing.T) {
	t.Parallel()
	require.NoError(t, TxMode{Isolation: ReadCommittedReadConsistent}.Check(4))
	require.ErrorIs(t, TxMode{Isolation: ReadCommittedReadConsistent}.Check(3), ErrTxMode)
	require.NoError(t, TxMode{Isolation: Snapshot}.Check(3))
	require.ErrorIs(t, TxMode{Isolation: "serializable"}.Check(5), ErrTxMode)
	require.ErrorIs(t, TxMode{LockTimeout: -time.Second}.Check(5), ErrTxMode)
}

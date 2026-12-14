package fb

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/nakagami/firebirdsql"
)

// Isolation is the isolation of data transactions.
type Isolation string

// Isolation levels of a profile. The empty one is ReadCommitted.
const (
	ReadCommitted               Isolation = "read-committed"
	ReadCommittedNoRecVersion   Isolation = "read-committed-no-rec-version"
	ReadCommittedReadConsistent Isolation = "read-consistency" // Firebird 4+
	Snapshot                    Isolation = "snapshot"
	SnapshotTableStability      Isolation = "table-stability"
)

// ErrTxMode is returned for transaction settings the server or the driver
// cannot take.
var ErrTxMode = errors.New("unsupported transaction settings")

// TxMode are the settings of the transactions an editor tab, a data load
// or a data save runs in.
type TxMode struct {
	Isolation   Isolation
	NoWait      bool          // fail on a lock conflict at once
	LockTimeout time.Duration // wait at most this long; 0 waits without a limit
}

// Check reports settings the server of major version cannot take.
func (m TxMode) Check(major int) error {
	switch m.Isolation {
	case "", ReadCommitted, ReadCommittedNoRecVersion, Snapshot, SnapshotTableStability:
	case ReadCommittedReadConsistent:
		if major < 4 {
			return fmt.Errorf("%w: READ CONSISTENCY needs Firebird 4.0 or later", ErrTxMode)
		}
	default:
		return fmt.Errorf("%w: isolation %q", ErrTxMode, m.Isolation)
	}
	if m.LockTimeout < 0 {
		return fmt.Errorf("%w: negative lock timeout", ErrTxMode)
	}
	return nil
}

func (m TxMode) params(readOnly bool) firebirdsql.TxParams {
	iso := map[Isolation]firebirdsql.TxIsolation{
		ReadCommittedNoRecVersion:   firebirdsql.TxReadCommittedNoRecVersion,
		ReadCommittedReadConsistent: firebirdsql.TxReadCommittedReadConsistency,
		Snapshot:                    firebirdsql.TxSnapshot,
		SnapshotTableStability:      firebirdsql.TxSnapshotTableStability,
	}[m.Isolation] // ReadCommitted otherwise
	return firebirdsql.TxParams{Isolation: iso, ReadOnly: readOnly, NoWait: m.NoWait, LockTimeout: m.LockTimeout}
}

// String describes the mode as SET TRANSACTION would, for the UI.
func (m TxMode) String() string {
	iso := map[Isolation]string{
		ReadCommittedNoRecVersion:   "READ COMMITTED NO RECORD_VERSION",
		ReadCommittedReadConsistent: "READ COMMITTED READ CONSISTENCY",
		Snapshot:                    "SNAPSHOT",
		SnapshotTableStability:      "SNAPSHOT TABLE STABILITY",
	}[m.Isolation]
	if iso == "" {
		iso = "READ COMMITTED RECORD_VERSION"
	}
	parts := []string{iso}
	switch {
	case m.NoWait:
		parts = append(parts, "NO WAIT")
	case m.LockTimeout > 0:
		parts = append(parts, "WAIT", "LOCK TIMEOUT "+strconv.Itoa(seconds(m.LockTimeout)))
	default:
		parts = append(parts, "WAIT")
	}
	return strings.Join(parts, " ")
}

func seconds(d time.Duration) int {
	return int((d + time.Second - 1) / time.Second)
}

// withMode puts the mode in the context of BeginTx.
func withMode(ctx context.Context, m TxMode, readOnly bool) context.Context {
	return firebirdsql.WithTxParams(ctx, m.params(readOnly))
}

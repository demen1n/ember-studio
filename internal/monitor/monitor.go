// Package monitor reads the monitoring tables (MON$) of a database: what is
// connected, which transactions are open and which statements run.
package monitor

import (
	"context"
	"errors"

	"github.com/demen1n/ember-studio/internal/meta"
)

// ErrGone is returned for an attachment or statement that has ended.
var ErrGone = errors.New("already ended")

// States of attachments, transactions and statements (MON$STATE).
const (
	StateIdle    = 0
	StateActive  = 1
	StateStalled = 2 // a statement with an open cursor
)

// Stats is the work done since the start of an object, as MON$IO_STATS and
// MON$RECORD_STATS count it.
type Stats struct {
	Reads    int64 `json:"reads"`
	Writes   int64 `json:"writes"`
	Fetches  int64 `json:"fetches"`
	Marks    int64 `json:"marks"`
	SeqReads int64 `json:"seqReads"`
	IdxReads int64 `json:"idxReads"`
	Inserts  int64 `json:"inserts"`
	Updates  int64 `json:"updates"`
	Deletes  int64 `json:"deletes"`
}

// Database is the state of the database. The distance from the oldest
// transactions to the next one tells whether garbage piles up.
type Database struct {
	PageSize          int    `json:"pageSize"`
	Pages             int64  `json:"pages"`
	PageBuffers       int    `json:"pageBuffers"`
	OldestTransaction int64  `json:"oldestTransaction"`
	OldestActive      int64  `json:"oldestActive"`
	OldestSnapshot    int64  `json:"oldestSnapshot"`
	NextTransaction   int64  `json:"nextTransaction"`
	SweepInterval     int    `json:"sweepInterval"`
	ForcedWrites      bool   `json:"forcedWrites"`
	ReadOnly          bool   `json:"readOnly"`
	BackupState       int    `json:"backupState"` // 0 normal, 1 stalled (nbackup), 2 merge
	Created           string `json:"created"`
	Stats             Stats  `json:"stats"`
}

// Attachment is a connection to the database.
type Attachment struct {
	ID        int64  `json:"id"`
	State     int    `json:"state"`
	System    bool   `json:"system"` // garbage collector, cache writer
	Own       bool   `json:"own"`    // of this program
	User      string `json:"user"`
	Role      string `json:"role"`
	Address   string `json:"address"`
	Host      string `json:"host"`
	OSUser    string `json:"osUser"`
	Process   string `json:"process"`
	PID       int64  `json:"pid"`
	ServerPID int64  `json:"serverPid"`
	Protocol  string `json:"protocol"`
	Client    string `json:"client"`
	Charset   string `json:"charset"`
	Since     string `json:"since"` // server time
	Age       int64  `json:"age"`   // seconds
	Stats     Stats  `json:"stats"`
}

// Transaction is an open transaction.
type Transaction struct {
	ID           int64  `json:"id"`
	AttachmentID int64  `json:"attachmentId"`
	State        int    `json:"state"`
	Since        string `json:"since"`
	Age          int64  `json:"age"`
	Isolation    string `json:"isolation"`
	LockTimeout  int    `json:"lockTimeout"` // -1 waits forever, 0 does not wait
	ReadOnly     bool   `json:"readOnly"`
	AutoCommit   bool   `json:"autoCommit"`
	OldestActive int64  `json:"oldestActive"`
	Stats        Stats  `json:"stats"`
}

// Statement is a prepared statement; Since and Age are empty when it does
// not run. SQL is the beginning of the text, see ReadText.
type Statement struct {
	ID            int64  `json:"id"`
	AttachmentID  int64  `json:"attachmentId"`
	TransactionID int64  `json:"transactionId"` // 0 if none
	State         int    `json:"state"`
	Since         string `json:"since"`
	Age           int64  `json:"age"`
	SQL           string `json:"sql"`
	Stats         Stats  `json:"stats"`
}

// Snapshot is the state of a database at one moment.
type Snapshot struct {
	Taken        string        `json:"taken"` // server time
	Database     Database      `json:"database"`
	Attachments  []Attachment  `json:"attachments"`
	Transactions []Transaction `json:"transactions"`
	Statements   []Statement   `json:"statements"`
}

// Read takes a snapshot. The server fixes the monitoring tables at the
// first read in a transaction, so q must be a transaction of its own.
// Without the rights of an administrator the server shows only the
// attachments of the same user.
func Read(ctx context.Context, q meta.Querier, charset string) (Snapshot, error) {
	r := reader{q: q, charset: charset}
	out := Snapshot{Attachments: []Attachment{}, Transactions: []Transaction{}, Statements: []Statement{}}
	for _, read := range []func(context.Context, *Snapshot) error{
		r.database, r.attachments, r.transactions, r.statements,
	} {
		if err := read(ctx, &out); err != nil {
			return Snapshot{}, err
		}
	}
	return out, nil
}

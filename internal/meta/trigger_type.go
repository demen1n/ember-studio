package meta

import (
	"strings"
)

// TriggerKind tells what a trigger fires on.
type TriggerKind int

// Trigger kinds.
const (
	TriggerDML TriggerKind = iota // on a table or view
	TriggerDB                     // on database events
	TriggerDDL                    // on DDL statements (FB3+)
)

// Bits of RDB$TRIGGER_TYPE, checked on Firebird 5.0.
const (
	typeDB       = 1 << 13 // 8192 + event number
	typeDDL      = 1 << 14 // event bits, phase in bit 0
	ddlPhaseBit  = 1
	ddlAnyEvents = 0x7FFF_FFFF_FFFF_DFFE // every bit but phase and typeDB
)

// dmlEvents are the slot values of a DML trigger type.
var dmlEvents = [...]string{1: "INSERT", 2: "UPDATE", 3: "DELETE"}

// dbEvents are the database trigger events, by 8192 + index.
var dbEvents = [...]string{"CONNECT", "DISCONNECT", "TRANSACTION START", "TRANSACTION COMMIT", "TRANSACTION ROLLBACK"}

// ddlEvents are the DDL trigger events, by bit number.
var ddlEvents = [...]string{
	1: "CREATE TABLE", 2: "ALTER TABLE", 3: "DROP TABLE",
	4: "CREATE PROCEDURE", 5: "ALTER PROCEDURE", 6: "DROP PROCEDURE",
	7: "CREATE FUNCTION", 8: "ALTER FUNCTION", 9: "DROP FUNCTION",
	10: "CREATE TRIGGER", 11: "ALTER TRIGGER", 12: "DROP TRIGGER",
	16: "CREATE EXCEPTION", 17: "ALTER EXCEPTION", 18: "DROP EXCEPTION",
	19: "CREATE VIEW", 20: "ALTER VIEW", 21: "DROP VIEW",
	22: "CREATE DOMAIN", 23: "ALTER DOMAIN", 24: "DROP DOMAIN",
	25: "CREATE ROLE", 26: "ALTER ROLE", 27: "DROP ROLE",
	28: "CREATE INDEX", 29: "ALTER INDEX", 30: "DROP INDEX",
	31: "CREATE SEQUENCE", 32: "ALTER SEQUENCE", 33: "DROP SEQUENCE",
	34: "CREATE USER", 35: "ALTER USER", 36: "DROP USER",
	37: "CREATE COLLATION", 38: "DROP COLLATION", 39: "ALTER CHARACTER SET",
	40: "CREATE PACKAGE", 41: "ALTER PACKAGE", 42: "DROP PACKAGE",
	43: "CREATE PACKAGE BODY", 44: "DROP PACKAGE BODY",
	45: "CREATE MAPPING", 46: "ALTER MAPPING", 47: "DROP MAPPING",
}

// TriggerType is a decoded RDB$TRIGGER_TYPE.
type TriggerType struct {
	Kind   TriggerKind `json:"kind"`
	Phase  string      `json:"phase"`  // BEFORE or AFTER; empty for database triggers
	Events []string    `json:"events"` // e.g. INSERT, UPDATE; CONNECT; CREATE TABLE
	Any    bool        `json:"any"`    // ANY DDL STATEMENT
}

// DecodeTriggerType decodes RDB$TRIGGER_TYPE. ok is false for a value that
// does not follow the known layout.
func DecodeTriggerType(v int64) (t TriggerType, ok bool) {
	switch {
	case v&typeDDL != 0 && v&typeDB == 0:
		return decodeDDL(v)
	case v&typeDB != 0 && v&typeDDL == 0:
		n := v - typeDB
		if n < 0 || n >= int64(len(dbEvents)) {
			return TriggerType{}, false
		}
		return TriggerType{Kind: TriggerDB, Events: []string{dbEvents[n]}}, true
	default:
		return decodeDML(v)
	}
}

// decodeDML follows TRIGGER_ACTION_SLOT of the Firebird sources:
// slot i holds ((v + 1) >> (2i - 1)) & 3, the phase is (v + 1) & 1.
func decodeDML(v int64) (TriggerType, bool) {
	if v < 1 || v > 114 {
		return TriggerType{}, false
	}

	t := TriggerType{Kind: TriggerDML, Phase: "BEFORE"}
	if (v+1)&1 == 1 {
		t.Phase = "AFTER"
	}

	seen := map[int64]bool{}
	for slot := int64(1); slot <= 3; slot++ {
		e := ((v + 1) >> (2*slot - 1)) & 3
		if e == 0 {
			break
		}
		if seen[e] {
			return TriggerType{}, false
		}
		seen[e] = true
		t.Events = append(t.Events, dmlEvents[e])
	}
	if len(t.Events) == 0 {
		return TriggerType{}, false
	}
	return t, true
}

func decodeDDL(v int64) (TriggerType, bool) {
	t := TriggerType{Kind: TriggerDDL, Phase: "BEFORE"}
	if v&ddlPhaseBit != 0 {
		t.Phase = "AFTER"
	}

	events := v &^ (typeDDL | ddlPhaseBit)
	if events|typeDDL == ddlAnyEvents {
		t.Any = true
		return t, true
	}

	for bit := 1; bit < len(ddlEvents); bit++ {
		if events&(1<<bit) == 0 {
			continue
		}
		if ddlEvents[bit] == "" {
			return TriggerType{}, false
		}
		t.Events = append(t.Events, ddlEvents[bit])
	}
	if len(t.Events) == 0 || events>>len(ddlEvents) != 0 {
		return TriggerType{}, false
	}
	return t, true
}

// SQL returns the trigger header part after the table, e.g.
// "BEFORE INSERT OR UPDATE", "ON CONNECT", "AFTER ANY DDL STATEMENT".
func (t TriggerType) SQL() string {
	if t.Kind == TriggerDB {
		return "ON " + strings.Join(t.Events, " OR ")
	}
	if t.Any {
		return t.Phase + " ANY DDL STATEMENT"
	}
	return t.Phase + " " + strings.Join(t.Events, " OR ")
}

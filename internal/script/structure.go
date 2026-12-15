package script

import "fmt"

// Structure picks the statements of a script that define the structure of
// a database, to run them in an empty one. Left out and counted in
// skipped: data (a comparison does not look at it), CREATE DATABASE and
// CONNECT (the database is there already), and what reaches beyond the
// database: users live in the security database of the server.
//
// It fails on what may define objects but cannot run here: a structure
// with holes would look like objects to drop.
func Structure(items []Item) (out []Item, skipped int, err error) {
	for i, it := range items {
		w := words(it.SQL, 3)
		verb := ""
		if len(w) > 0 {
			verb = w[0]
		}
		switch {
		case it.Kind == SetTerm || it.Kind == Ignored || it.Kind == AutoDDL || it.Kind == Commit:
			// Every statement is committed on its own.
		case it.Kind == Rollback:
			return nil, 0, fmt.Errorf("оператор %d: скрипт с ROLLBACK не описывает структуру базы", i+1)
		case isDatabase(w) || verb == "CONNECT":
			skipped++
		case it.Kind == Unsupported:
			if harmless[verb] {
				skipped++
				continue
			}
			return nil, 0, fmt.Errorf("оператор %d: %s", i+1, it.Note)
		case verb == "EXECUTE":
			return nil, 0, fmt.Errorf("оператор %d: EXECUTE может создавать объекты, а во временной базе не выполняется", i+1)
		case !it.DDL || beyondDatabase(it):
			skipped++
		default:
			out = append(out, it)
		}
	}
	return out, skipped, nil
}

// harmless are isql commands that define nothing.
var harmless = map[string]bool{"SHOW": true, "OUTPUT": true, "QUIT": true, "EXIT": true, "HELP": true, "SET": true}

func isDatabase(w []string) bool {
	return len(w) > 1 && (w[0] == "CREATE" || w[0] == "DROP") && w[1] == "DATABASE"
}

// beyondDatabase tells the DDL that changes the server or its files, not
// the structure of the database.
func beyondDatabase(it Item) bool {
	w := words(it.SQL, 5)
	if len(w) < 2 {
		return false
	}
	verb, rest := w[0], w[1:]
	if len(rest) > 2 && rest[0] == "OR" && rest[1] == "ALTER" {
		rest = rest[2:]
	}
	switch verb {
	case "CREATE", "ALTER", "DROP", "RECREATE":
	case "COMMENT": // COMMENT ON USER
		rest = rest[1:]
	default:
		return false
	}
	if len(rest) == 0 {
		return false
	}
	switch rest[0] {
	case "USER", "SHADOW", "DATABASE": // of a database: files, backup mode, encryption
		return true
	case "GLOBAL":
		return len(rest) > 1 && rest[1] == "MAPPING"
	default:
		return false
	}
}

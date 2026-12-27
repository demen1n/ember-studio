package meta

import "fmt"

// Template returns the source of a new routine of a kind. Its Name and
// Stamp are empty: the object does not exist yet.
func Template(kind Kind) (*Routine, error) {
	r := &Routine{Kind: kind}
	switch kind {
	case KindProcedure:
		r.Parts = []SourcePart{{Title: "Процедура", SQL: "CREATE OR ALTER PROCEDURE NEW_PROCEDURE (\n  ID INTEGER\n)\n" +
			"RETURNS (\n  RESULT VARCHAR(100)\n)\nAS\nBEGIN\n  RESULT = 'id ' || ID;\n  SUSPEND;\nEND"}}
	case KindFunction:
		r.Parts = []SourcePart{{Title: "Функция", SQL: "CREATE OR ALTER FUNCTION NEW_FUNCTION (\n  X INTEGER\n)\n" +
			"RETURNS INTEGER\nAS\nBEGIN\n  RETURN X;\nEND"}}
	case KindPackage:
		r.Parts = []SourcePart{
			{Title: "Заголовок", SQL: "CREATE OR ALTER PACKAGE NEW_PACKAGE\nAS\nBEGIN\n  FUNCTION ANSWER RETURNS INTEGER;\nEND"},
			{Title: "Тело", SQL: "RECREATE PACKAGE BODY NEW_PACKAGE\nAS\nBEGIN\n  FUNCTION ANSWER RETURNS INTEGER\n  AS\n  BEGIN\n    RETURN 42;\n  END\nEND"},
		}
	case KindTrigger:
		r.Parts = []SourcePart{{Title: "Тело", SQL: "AS\nBEGIN\n  /* NEW.ID = ... */\nEND"}}
		r.Text = "CREATE OR ALTER TRIGGER NEW_TRIGGER FOR NEW_TABLE\nACTIVE BEFORE INSERT POSITION 0\n" + r.Parts[0].SQL
		r.Trigger = &TriggerForm{
			Name: "NEW_TRIGGER", Active: true,
			Type: TriggerType{Kind: TriggerDML, Phase: "BEFORE", Events: []string{"INSERT"}},
		}
	case KindView:
		r.Parts = []SourcePart{{Title: "Представление", SQL: "CREATE OR ALTER VIEW NEW_VIEW (\n  ID,\n  NAME\n)\nAS\n" +
			"SELECT R.RDB$RELATION_ID, R.RDB$RELATION_NAME\n  FROM RDB$RELATIONS R"}}
	default:
		return nil, fmt.Errorf("%w: no template for %s", ErrNotEditable, kind)
	}
	return r, nil
}

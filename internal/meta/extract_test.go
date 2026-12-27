package meta

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExtract(t *testing.T) {
	t.Parallel()

	s := &Schema{
		Charset: "WIN1251",
		Roles:   []*Role{{Name: "R_READ"}},
		Grants:  []Grant{{GranteeKind: KindUser, Grantee: "IVAN", ObjectKind: KindRole, Object: "R_READ", Privilege: Member}},
	}
	const head = "-- Структура базы. Скрипт выполняется в пустой базе с той же кодировкой по умолчанию:\n" +
		"-- CREATE DATABASE '...' DEFAULT CHARACTER SET WIN1251;\n"

	assert.Equal(t, head+"\nCREATE ROLE R_READ;\n", s.Extract(false))
	assert.Equal(t, head+"\nCREATE ROLE R_READ;\n\nGRANT R_READ TO USER IVAN;\n", s.Extract(true))
}

func TestGaps(t *testing.T) {
	t.Parallel()

	s := &Schema{
		UserCollations: []string{"C_ONE"},
		Procedures:     []*Procedure{{Name: "P_WIPED"}, {Name: "P_OK", Source: "begin end"}, {Name: "P_SYS", System: true}},
		Triggers:       []*Trigger{{Name: "T_WIPED", Source: " "}},
	}
	assert.Equal(t, []string{
		"сортировки не извлекаются, создайте их заранее: C_ONE",
		"в базе нет исходного текста, операторы этих объектов не выполнятся: P_WIPED, T_WIPED",
	}, s.Gaps())
	assert.Empty(t, (&Schema{}).Gaps())
}

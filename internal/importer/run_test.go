package importer

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/fbtypes"
)

var testFields = []Field{
	{Name: "ID", Type: fbtypes.Type{Code: fbtypes.CodeInteger}, NotNull: true},
	{Name: "FULL_NAME", Type: fbtypes.Type{Code: fbtypes.CodeVarchar, CharLength: 10, Length: 40}},
	{Name: "Born", Type: fbtypes.Type{Code: fbtypes.CodeDate}},
	{Name: "TOTAL", Type: fbtypes.Type{Code: fbtypes.CodeInt64}, ReadOnly: true},
	{Name: "SOURCE", Type: fbtypes.Type{Code: fbtypes.CodeVarchar, CharLength: 10, Length: 40}},
}

func TestAutoMap(t *testing.T) {
	t.Parallel()
	got := AutoMap([]string{"id", "Full Name", "born", "total", "id"}, testFields)
	assert.Equal(t, []FieldMap{
		{Field: "ID", Source: FromColumn, Column: 0},
		{Field: "FULL_NAME", Source: FromColumn, Column: 1},
		{Field: "Born", Source: FromColumn, Column: 2},
		{Field: "TOTAL", Source: FromSkip},
		{Field: "SOURCE", Source: FromSkip},
	}, got)
}

func TestStatement(t *testing.T) {
	t.Parallel()
	job := Job{Table: "PEOPLE", Fields: testFields, Map: []FieldMap{
		{Field: "ID", Source: FromGenerator, Generator: "GEN_ID"},
		{Field: "FULL_NAME", Source: FromColumn, Column: 1},
		{Field: "Born", Source: FromColumn, Column: 0},
		{Field: "TOTAL", Source: FromSkip},
		{Field: "SOURCE", Source: FromConst, Value: "файл"},
	}}
	sql, params, err := statement(job, 2, false)
	require.NoError(t, err)
	assert.Equal(t, `INSERT INTO PEOPLE (ID, FULL_NAME, "Born", SOURCE) VALUES (NEXT VALUE FOR GEN_ID, ?, ?, ?)`, sql)
	require.Len(t, params, 3)
	assert.Equal(t, "файл", params[2].value)

	sql, _, err = statement(job, 2, true)
	require.NoError(t, err)
	assert.Equal(t, `INSERT INTO PEOPLE (ID, FULL_NAME, "Born", SOURCE) VALUES (NEXT VALUE FOR GEN_ID, ?, ?, ?)`, sql, "native types in a batch")
	job.Fields = append([]Field{
		{Name: "SUM", Type: fbtypes.Type{Code: fbtypes.CodeInt64, SubType: fbtypes.SubTypeNumeric, Precision: 12, Scale: -2}},
		{Name: "SEEN", Type: fbtypes.Type{Code: fbtypes.CodeTimestampTZ}},
	}, testFields...)
	job.Map = append([]FieldMap{{Field: "SUM", Source: FromColumn, Column: 0}, {Field: "SEEN", Source: FromColumn, Column: 1}}, job.Map...)
	sql, _, err = statement(job, 2, true)
	require.NoError(t, err)
	assert.Equal(t, `INSERT INTO PEOPLE ("SUM", SEEN, ID, FULL_NAME, "Born", SOURCE) VALUES (?, CAST(? AS VARCHAR(100)), NEXT VALUE FOR GEN_ID, ?, ?, ?)`, sql)
	job.Fields, job.Map = testFields, job.Map[2:]

	job.Mode, job.Match = ModeMerge, []string{"FULL_NAME"}
	sql, err = SQL(job, 2)
	require.NoError(t, err)
	assert.Equal(t, `UPDATE OR INSERT INTO PEOPLE (ID, FULL_NAME, "Born", SOURCE) VALUES (NEXT VALUE FOR GEN_ID, ?, ?, ?) MATCHING (FULL_NAME)`, sql)

	bad := []func(j *Job){
		func(j *Job) { j.Match = []string{"TOTAL"} },
		func(j *Job) { j.Match = nil },
		func(j *Job) { j.Map[1].Column = 5 },
		func(j *Job) { j.Map[3].Source = FromColumn },
		func(j *Job) { j.Map[0].Generator = "" },
		func(j *Job) { j.Map = []FieldMap{{Field: "NOPE", Source: FromColumn}} },
		func(j *Job) { j.Map = nil },
		func(j *Job) { j.Map[4].Value = "слишком длинная константа" },
	}
	for i, edit := range bad {
		j := job
		j.Map = append([]FieldMap(nil), job.Map...)
		edit(&j)
		_, err := SQL(j, 2)
		require.Error(t, err, "case %d", i)
	}
}

func TestConvert(t *testing.T) {
	t.Parallel()
	id := param{field: fbtypes.Type{Code: fbtypes.CodeInteger}, notNull: true}
	name := param{field: fbtypes.Type{Code: fbtypes.CodeVarchar, CharLength: 5, Length: 5}}
	job := Job{CheckText: func(s string) error {
		if s == "☕" {
			return assert.AnError
		}
		return nil
	}}
	_, err := convert(id, "", job)
	require.ErrorIs(t, err, fbtypes.ErrValue, "NULL in NOT NULL")
	v, err := convert(name, "", job)
	require.NoError(t, err)
	assert.Equal(t, "", v)
	job.EmptyNull = true
	v, err = convert(name, "", job)
	require.NoError(t, err)
	assert.Nil(t, v)
	_, err = convert(name, "☕", job)
	require.ErrorIs(t, err, assert.AnError)
}

func TestWriteReport(t *testing.T) {
	t.Parallel()
	var b bytes.Buffer
	require.NoError(t, WriteReport(&b, []string{"ID", "Имя"}, []RowError{
		{Line: 3, Values: []string{"x", "Пётр; мл."}, Error: `"x": value does not fit`},
		{Line: 7, Values: []string{"1"}, Error: "duplicate"},
	}))
	assert.Equal(t, "\uFEFFСтрока;ID;Имя;Ошибка\n3;x;\"Пётр; мл.\";\"\"\"x\"\": value does not fit\"\n7;1;;duplicate\n", b.String())
}

//go:build integration && !race

package importer_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/fb/fbtest"
	"github.com/demen1n/ember-studio/internal/fbtypes"
	"github.com/demen1n/ember-studio/internal/importer"
)

func TestLoad100k(t *testing.T) {
	srv := fbtest.Servers(t)[0]
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	conn := fbtest.Open(ctx, t, srv, "WIN1251")
	fbtest.Exec(ctx, t, conn, fmt.Sprintf(peopleDDL, "varchar(100)"))

	var b strings.Builder
	b.WriteString("Код;ФИО;Дата рождения;Оклад;Работает;Примечание\r\n")
	const rows = 100_000
	for i := 1; i <= rows; i++ {
		fmt.Fprintf(&b, "%d;Иванов Пётр №%d;%02d.%02d.19%02d;%d,%02d;да;\"заметка; с точкой %d\"\r\n",
			i, i, i%28+1, i%12+1, i%100, i*10, i%100, i)
	}
	path := writeCP1251(t, b.String())
	file := importer.FileOptions{Path: path, Format: importer.FormatCSV, Encoding: importer.EncodingAuto, Delimiter: ";", Quote: true, Header: true}
	src, err := importer.Open(file)
	require.NoError(t, err)
	flds := fields(ctx, t, conn, "PEOPLE")
	job := importer.Job{
		Table: "PEOPLE", Fields: flds, Map: importer.AutoMap(src.Columns(), flds), EmptyNull: true,
		Format: fbtypes.ParseFormat{DateOrder: "DMY", DecimalComma: true},
	}
	require.NoError(t, src.Close())
	job.Map[0] = importer.FieldMap{Field: "ID", Source: importer.FromColumn, Column: 0}
	job.Map[1] = importer.FieldMap{Field: "NAME", Source: importer.FromColumn, Column: 1}
	job.Map[2] = importer.FieldMap{Field: "BORN", Source: importer.FromColumn, Column: 2}
	job.Map[3] = importer.FieldMap{Field: "SALARY", Source: importer.FromColumn, Column: 3}
	job.Map[4] = importer.FieldMap{Field: "ACTIVE", Source: importer.FromColumn, Column: 4}
	job.Map[5] = importer.FieldMap{Field: "NOTE", Source: importer.FromColumn, Column: 5}
	job.Map[6] = importer.FieldMap{Field: "SOURCE", Source: importer.FromConst, Value: "файл"}
	job.Map[7] = importer.FieldMap{Field: "CREATED", Source: importer.FromConst, Value: "2024-05-06 07:08:09"}

	started := time.Now()
	res := load(ctx, t, conn, file, job, true)
	elapsed := time.Since(started)
	require.NoError(t, res.Err)
	t.Logf("%d rows in %s", res.Loaded, elapsed)
	assert.Less(t, elapsed, 30*time.Second)
	assert.Equal(t, rows, res.Loaded)
	assert.Equal(t, rows, res.Committed)
	assert.EqualValues(t, rows, count(ctx, t, conn, "select count(*) from people where source = 'файл' and active"))
	assert.EqualValues(t, 1, count(ctx, t, conn,
		"select count(*) from people where id = 12345 and name = 'Иванов Пётр №12345' and born = '1945-10-26' and salary = 123450.45 and note = 'заметка; с точкой 12345'"))
}

//go:build integration

package importer_test

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/text/encoding/charmap"

	"github.com/demen1n/ember-studio/internal/fb"
	"github.com/demen1n/ember-studio/internal/fb/fbtest"
	"github.com/demen1n/ember-studio/internal/fbtypes"
	"github.com/demen1n/ember-studio/internal/importer"
	"github.com/demen1n/ember-studio/internal/meta"
)

type beginner struct{ att *fb.Attachment }

// batcher is a beginner that also loads in batches.
type batcher struct{ beginner }

type batch struct{ b *fb.Batch }

func (b batcher) PrepareBatch(ctx context.Context, query string, continueOnError bool) (importer.Batch, error) {
	fb, err := b.att.PrepareBatch(ctx, query, continueOnError)
	if err != nil {
		return nil, err
	}
	return batch{fb}, nil
}

func (b batch) Add(args []any) error { return b.b.Add(args) }
func (b batch) Close() error         { return b.b.Close() }

func (b batch) Exec(ctx context.Context) ([]importer.BatchFailure, error) {
	errs, err := b.b.Exec(ctx)
	out := make([]importer.BatchFailure, len(errs))
	for i, e := range errs {
		out[i] = importer.BatchFailure{Row: e.Row, Err: e.Err}
	}
	return out, err
}

func (b beginner) BeginTx(ctx context.Context) (importer.Tx, error) {
	tx, err := b.att.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	return tx, nil
}

func fields(ctx context.Context, t *testing.T, conn *fb.Conn, table string) []importer.Field {
	t.Helper()
	s, err := meta.NewCache(conn, slog.New(slog.DiscardHandler)).Reload(ctx)
	require.NoError(t, err)
	tb, ok := s.Table(table)
	require.True(t, ok)
	out := make([]importer.Field, 0, len(tb.Fields))
	for _, f := range tb.Fields {
		out = append(out, importer.Field{Name: f.Name, Type: f.Type.Type, NotNull: f.NotNull, ReadOnly: f.Computed != ""})
	}
	return out
}

func count(ctx context.Context, t *testing.T, conn *fb.Conn, q string) int64 {
	t.Helper()
	tx, err := conn.BeginReadOnly(ctx)
	require.NoError(t, err)
	defer tx.Rollback() //nolint:errcheck // read only
	var n int64
	require.NoError(t, tx.QueryRowContext(ctx, q).Scan(&n))
	return n
}

func writeCP1251(t *testing.T, text string) string {
	t.Helper()
	b, err := charmap.Windows1251.NewEncoder().String(text)
	require.NoError(t, err)
	p := filepath.Join(t.TempDir(), "data.csv")
	require.NoError(t, os.WriteFile(p, []byte(b), 0o600))
	return p
}

func load(ctx context.Context, t *testing.T, conn *fb.Conn, file importer.FileOptions, job importer.Job, batched bool) importer.Result {
	t.Helper()
	src, err := importer.Open(file)
	require.NoError(t, err)
	defer src.Close() //nolint:errcheck // test
	att, err := conn.Attach(ctx)
	require.NoError(t, err)
	defer att.Close() //nolint:errcheck // test
	job.CheckText = func(s string) error { return fb.CheckText(conn.Charset(), s) }
	var db importer.Beginner = beginner{att}
	if batched {
		db = batcher{beginner{att}}
	}
	return importer.Run(ctx, db, job, src, func(importer.Progress) {})
}

const peopleDDL = `create table people (
    id integer not null primary key,
    name varchar(30) not null,
    born date,
    salary numeric(12,2),
    active boolean,
    note %s,
    source varchar(10),
    created timestamp
)`

func TestLoad100k(t *testing.T) {
	t.Parallel()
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

func TestDryRunAndErrors(t *testing.T) {
	t.Parallel()
	for _, batched := range []bool{true, false} {
		t.Run(fmt.Sprintf("batched=%v", batched), func(t *testing.T) {
			t.Parallel()
			testDryRunAndErrors(t, batched)
		})
	}
}

func testDryRunAndErrors(t *testing.T, batched bool) {
	srv := fbtest.Servers(t)[0]
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	conn := fbtest.Open(ctx, t, srv, "UTF8")
	fbtest.Exec(ctx, t, conn, fmt.Sprintf(peopleDDL, "blob sub_type text"), "create sequence gen_people")

	data := "name;born;salary\nПётр;2024-01-02;10\nслишком длинное имя, больше тридцати символов;2024-01-02;1\nАнна;2024-02-30;1\nОлег;;1e5\nИван;2024-03-04;5.5\n"
	path := filepath.Join(t.TempDir(), "d.csv")
	require.NoError(t, os.WriteFile(path, []byte(data), 0o600))
	file := importer.FileOptions{Path: path, Format: importer.FormatCSV, Encoding: importer.EncodingAuto, Delimiter: ";", Header: true}
	flds := fields(ctx, t, conn, "PEOPLE")
	job := importer.Job{Table: "PEOPLE", Fields: flds, EmptyNull: true, ContinueOnError: true, BatchSize: 2, DryRun: true, Map: []importer.FieldMap{
		{Field: "ID", Source: importer.FromGenerator, Generator: "GEN_PEOPLE"},
		{Field: "NAME", Source: importer.FromColumn, Column: 0},
		{Field: "BORN", Source: importer.FromColumn, Column: 1},
		{Field: "SALARY", Source: importer.FromColumn, Column: 2},
	}}

	res := load(ctx, t, conn, file, job, batched)
	require.NoError(t, res.Err)
	assert.Equal(t, importer.Progress{Read: 5, Loaded: 2, Failed: 3}, res.Progress)
	assert.Zero(t, res.Committed)
	assert.EqualValues(t, 0, count(ctx, t, conn, "select count(*) from people"), "a dry run leaves nothing")
	require.Len(t, res.Errors, 3)
	assert.Equal(t, []int{3, 4, 5}, []int{res.Errors[0].Line, res.Errors[1].Line, res.Errors[2].Line})
	assert.Contains(t, res.Errors[0].Error, "NAME")
	var report bytes.Buffer
	require.NoError(t, importer.WriteReport(&report, []string{"name", "born", "salary"}, res.Errors))
	assert.Contains(t, report.String(), "\n4;Анна;2024-02-30;1;")

	// stop at the first error: the open batch is rolled back
	job.DryRun, job.ContinueOnError = false, false
	res = load(ctx, t, conn, file, job, batched)
	require.Error(t, res.Err)
	assert.Contains(t, res.Err.Error(), "line 3")
	assert.Zero(t, res.Committed, "Пётр was in the batch that failed")
	assert.EqualValues(t, 0, count(ctx, t, conn, "select count(*) from people"))
	job.BatchSize = 1
	res = load(ctx, t, conn, file, job, batched)
	assert.Equal(t, 1, res.Committed, "with batches of one row Пётр was committed before the error")
	assert.EqualValues(t, 1, count(ctx, t, conn, "select count(*) from people"))

	// UPDATE OR INSERT by name
	job.Mode, job.Match, job.ContinueOnError = importer.ModeMerge, []string{"NAME"}, true
	job.Map[0] = importer.FieldMap{Field: "ID", Source: importer.FromGenerator, Generator: "GEN_PEOPLE"}
	for range 2 {
		res = load(ctx, t, conn, file, job, batched)
		require.NoError(t, res.Err)
		assert.Equal(t, 2, res.Committed)
		assert.EqualValues(t, 2, count(ctx, t, conn, "select count(*) from people"), "Пётр updated, Иван added once")
	}

	// a cancelled load stops and rolls back its open batch
	src, err := importer.Open(file)
	require.NoError(t, err)
	defer src.Close() //nolint:errcheck // test
	att, err := conn.Attach(ctx)
	require.NoError(t, err)
	defer att.Close() //nolint:errcheck // test
	cctx, stop := context.WithCancel(ctx)
	stop()
	res = importer.Run(cctx, batcher{beginner{att}}, job, src, func(importer.Progress) {})
	assert.True(t, res.Canceled || res.Err != nil, "%+v", res)
	assert.Zero(t, res.Committed)
}

// Types the driver converts itself in a batch, and time zones, which go as text.
func TestBatchTypes(t *testing.T) {
	t.Parallel()
	srv := fbtest.Servers(t)[0]
	if srv.Major < 4 {
		t.Skip("INT128, DECFLOAT and time zones need Firebird 4")
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	conn := fbtest.Open(ctx, t, srv, "UTF8")
	fbtest.Exec(ctx, t, conn, `create table kinds (small numeric(4,2), money numeric(18,4), big numeric(38,2),
    whole int128, d16 decfloat(16), d34 decfloat(34), seen timestamp with time zone, at_time time with time zone)`)

	data := "small;money;big;whole;d16;d34;seen;at_time\n" +
		"-1.25;12345678901234.5678;123456789012345678901234567890123456.78;-170141183460469231731687303715884105728;" +
		"0.1;1.234567890123456789012345678901234;2024-07-01 12:30:15 Europe/Berlin;10:20:30 +05:30\n" +
		";;;;;;;\n"
	path := filepath.Join(t.TempDir(), "k.csv")
	require.NoError(t, os.WriteFile(path, []byte(data), 0o600))
	file := importer.FileOptions{Path: path, Format: importer.FormatCSV, Encoding: importer.EncodingAuto, Delimiter: ";", Header: true}
	flds := fields(ctx, t, conn, "KINDS")
	job := importer.Job{Table: "KINDS", Fields: flds, EmptyNull: true}
	for i, f := range flds {
		job.Map = append(job.Map, importer.FieldMap{Field: f.Name, Source: importer.FromColumn, Column: i})
	}

	res := load(ctx, t, conn, file, job, true)
	require.NoError(t, res.Err)
	assert.Equal(t, 2, res.Committed)
	assert.EqualValues(t, 1, count(ctx, t, conn, `select count(*) from kinds where small = -1.25 and money = 12345678901234.5678
    and big = 123456789012345678901234567890123456.78 and whole = cast('-170141183460469231731687303715884105728' as int128)
    and d16 = cast('0.1' as decfloat(16)) and d34 = cast('1.234567890123456789012345678901234' as decfloat(34))
    and seen = timestamp '2024-07-01 12:30:15 Europe/Berlin' and at_time = time '10:20:30 +05:30'`))
	assert.EqualValues(t, 1, count(ctx, t, conn, "select count(*) from kinds where small is null and whole is null and d34 is null and seen is null"))
}

func TestBlobRowByRow(t *testing.T) {
	t.Parallel()
	srv := fbtest.Servers(t)[0]
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	conn := fbtest.Open(ctx, t, srv, "UTF8")
	fbtest.Exec(ctx, t, conn, fmt.Sprintf(peopleDDL, "blob sub_type text"))

	path := filepath.Join(t.TempDir(), "b.csv")
	require.NoError(t, os.WriteFile(path, []byte("1;Пётр;"+strings.Repeat("длинная заметка ", 1000)+"\n2;Анна;\n"), 0o600))
	file := importer.FileOptions{Path: path, Format: importer.FormatCSV, Encoding: importer.EncodingUTF8, Delimiter: ";"}
	job := importer.Job{Table: "PEOPLE", Fields: fields(ctx, t, conn, "PEOPLE"), EmptyNull: true, Map: []importer.FieldMap{
		{Field: "ID", Source: importer.FromColumn, Column: 0},
		{Field: "NAME", Source: importer.FromColumn, Column: 1},
		{Field: "NOTE", Source: importer.FromColumn, Column: 2},
	}}
	res := load(ctx, t, conn, file, job, true)
	require.NoError(t, res.Err)
	assert.Equal(t, 2, res.Committed)
	assert.EqualValues(t, 16000, count(ctx, t, conn, "select char_length(note) from people where id = 1"))
	assert.EqualValues(t, 1, count(ctx, t, conn, "select count(*) from people where id = 2 and note is null"))
}

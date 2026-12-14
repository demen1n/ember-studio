package search

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/meta"
)

// fakeSources returns sources containing the needle, as the server would.
type fakeSources struct {
	list   []meta.Source
	needle string
	kinds  []meta.Kind
}

func (f *fakeSources) SearchSources(_ context.Context, kinds []meta.Kind, needle string, fn func(meta.Source) error) error {
	f.needle, f.kinds = needle, kinds
	for _, s := range f.list {
		if err := fn(s); err != nil {
			return err
		}
	}
	return nil
}

func testSchema() *meta.Schema {
	return &meta.Schema{
		Domains: []*meta.Domain{{Name: "D_AMOUNT", Check: "CHECK (VALUE > 0)", Default: "DEFAULT 0", Description: "an amount"}},
		Tables: []*meta.Table{
			{Name: "ORDERS", Fields: []*meta.Field{
				{Name: "AMOUNT", Description: "order amount"},
				{Name: "TOTAL", Computed: "(AMOUNT * 2)"},
			}},
			{Name: "RDB$X", System: true, Fields: []*meta.Field{{Name: "AMOUNT"}}},
		},
		Exceptions: []*meta.Exception{{Name: "E_AMOUNT", Message: "bad amount"}},
		Procedures: []*meta.Procedure{{Name: "P", Description: "amount"}},
	}
}

func TestRun(t *testing.T) {
	t.Parallel()
	src := &fakeSources{list: []meta.Source{
		{Kind: meta.KindPackage, Name: "PK", Part: meta.PartHeader, Text: "procedure p;"},
		{Kind: meta.KindPackage, Name: "PK", Part: meta.PartBody, Text: "begin\n  x = amount;\nend"},
		{Kind: meta.KindProcedure, Name: "P", Text: "begin\n  -- amount\nend"},
	}}
	got, err := Run(context.Background(), testSchema(), src, Options{Text: "amount", SkipComments: true})
	require.NoError(t, err)

	names := make([]string, 0, len(got))
	for _, r := range got {
		names = append(names, r.Kind+" "+r.Name+" "+r.Part)
	}
	assert.Equal(t, []string{
		"table ORDERS field AMOUNT",
		"table ORDERS field TOTAL",
		"package PK body",
		"exception E_AMOUNT message",
	}, names, "no header without a match, no match in a comment, no descriptions, no system objects")
	assert.Equal(t, "amount", src.needle)
	assert.Equal(t, Kinds, src.kinds)
}

func TestRunOptions(t *testing.T) {
	t.Parallel()
	src := &fakeSources{}
	got, err := Run(context.Background(), testSchema(), src,
		Options{Text: "amo+unt", Regex: true, Descriptions: true, Kinds: []string{"table", "procedure", "nope"}})
	require.NoError(t, err)
	assert.Empty(t, src.needle, "a regular expression reads every source")
	assert.Equal(t, []meta.Kind{meta.KindTable, meta.KindProcedure}, src.kinds)

	names := make([]string, 0, len(got))
	for _, r := range got {
		names = append(names, r.Kind+" "+r.Name+" "+r.Part)
	}
	assert.Equal(t, []string{
		"table ORDERS description",
		"table ORDERS field AMOUNT",
		"table ORDERS field TOTAL",
		"procedure P description",
	}, names)
}

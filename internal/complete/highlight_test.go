package complete

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The editor highlights Firebird words from its own list; every word that
// completion offers must be highlighted too.
func TestHighlighterKnowsCompletionWords(t *testing.T) {
	t.Parallel()

	src, err := os.ReadFile("../../frontend/src/monaco/firebirdWords.ts")
	require.NoError(t, err)

	known := map[string]bool{}
	for _, block := range regexp.MustCompile("(?s)`([^`]*)`").FindAllStringSubmatch(string(src), -1) {
		for _, w := range strings.Fields(block[1]) {
			known[w] = true
		}
	}
	require.NotEmpty(t, known)

	all := append(append(make([]word, 0, len(keywords)+len(builtins)), keywords...), builtins...)
	for _, kw := range all {
		for _, w := range strings.Fields(kw.text) {
			assert.True(t, known[w], "%s (from %q) is missing in firebirdWords.ts", w, kw.text)
		}
	}
}

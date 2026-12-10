//go:build !race

package complete

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// TestCompleteSpeed guards the M4 requirement: an answer in under 30 ms for
// a 5000-line text. The benchmarks give the details.
func TestCompleteSpeed(t *testing.T) {
	x := bigSchemaIndex()
	text, cursor := bigText()
	x.Complete(text, cursor, ".") // warm up

	const runs = 20
	start := time.Now()
	for range runs {
		x.Complete(text, cursor, ".")
		x.Complete(text, len(text), "")
	}
	per := time.Since(start) / (2 * runs)
	assert.Less(t, per, 30*time.Millisecond)
	t.Logf("%v per request", per)
}

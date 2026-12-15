package monitor

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMarkOwn(t *testing.T) {
	t.Parallel()
	const me = "10.0.0.1/5001"
	list := []Attachment{
		{ID: 1, PID: 7, Host: "pc", Process: "ember", Address: me},
		{ID: 2, PID: 7, Host: "pc", Process: "ember", Address: "10.0.0.1/5002"},
		{ID: 3, PID: 7, Host: "pc", Process: "ember", Address: "10.0.0.2/5001"}, // another computer
		{ID: 4, PID: 8, Host: "pc", Process: "ember", Address: me},              // another process
		{ID: 5}, // a system attachment
	}
	markOwn(list, 1)
	var own []int64
	for _, a := range list {
		if a.Own {
			own = append(own, a.ID)
		}
	}
	assert.Equal(t, []int64{1, 2}, own)

	// Without a process ID only the current attachment is known.
	list = []Attachment{{ID: 1}, {ID: 2}}
	markOwn(list, 2)
	assert.False(t, list[0].Own)
	assert.True(t, list[1].Own)
}

func TestIsolation(t *testing.T) {
	t.Parallel()
	assert.Equal(t, "SNAPSHOT", isolation(1))
	assert.Equal(t, "READ COMMITTED READ CONSISTENCY", isolation(4))
	assert.Equal(t, "9", isolation(9))
}

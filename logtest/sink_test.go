package logtest

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/upfluence/log"
	"github.com/upfluence/log/record"
	"github.com/upfluence/log/sink/multi"
)

type extractor struct{}

func (extractor) Extract(context.Context, record.Level) []record.Field {
	return []record.Field{log.Field("trace_id", "abc")}
}

func TestSink(t *testing.T) {
	var (
		s = NewSink()
		l = WrapTestingLogger(
			t,
			log.WithSink(multi.NewSink(s, NewTestingSink(t))),
			log.WithContextExtractor(extractor{}),
		)
		errBoom = errors.New("boom")
	)

	l.WithContext(context.WithValue(context.Background(), extractor{}, 1)).
		WithField(log.Field("id", 1)).
		WithField(log.Field("id", 2)).
		WithError(errBoom).
		Warningf("failed %d", 3)
	l.Info("done")

	entries := s.Entries()

	require.Len(t, entries, 2)

	for i := range entries {
		assert.False(t, entries[i].Time.IsZero())
		entries[i].Time = entries[0].Time
	}

	id, ok := entries[0].Field("id")

	assert.True(t, ok)
	assert.Equal(t, "2", id)

	traceID, ok := entries[0].Field("trace_id")

	assert.True(t, ok)
	assert.Equal(t, "abc", traceID)

	_, ok = entries[1].Field("id")

	assert.False(t, ok)
	assert.Equal(t, record.Warning, entries[0].Level)
	assert.Equal(t, "failed 3", entries[0].Message)
	assert.Equal(t, []error{errBoom}, entries[0].Errs)
	assert.Equal(t, Entry{Time: entries[0].Time, Level: record.Info, Message: "done"}, entries[1])

	s.Reset()

	assert.Empty(t, s.Entries())
}

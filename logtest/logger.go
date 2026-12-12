package logtest

import (
	"context"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/upfluence/errors"

	"github.com/upfluence/log"
	"github.com/upfluence/log/record"
	"github.com/upfluence/log/sink"
	"github.com/upfluence/log/sink/writer"
)

// WrapTestingLogger returns a logger writing its records to t.Log. The
// options are applied after the default sink, e.g. a context extractor or a
// sink also recording the records:
//
//	logtest.WrapTestingLogger(t, log.WithSink(multi.NewSink(rec, logtest.NewTestingSink(t))))
func WrapTestingLogger(t testing.TB, opts ...log.LoggerOption) log.Logger {
	return &testingLogger{
		t: t,
		Logger: log.NewLogger(
			append([]log.LoggerOption{log.WithSink(NewTestingSink(t))}, opts...)...,
		),
	}
}

// NewTestingSink returns a sink writing the records to t.Log, one call per
// record. The records logged once the test ended, e.g. by a goroutine still
// running, are dropped: t.Log panics then.
func NewTestingSink(t testing.TB) sink.Sink {
	ts := testingSink{t: t, formatter: writer.NewFastFormatter()}

	t.Cleanup(func() { ts.done.Store(true) })

	return &ts
}

type testingSink struct {
	t         testing.TB
	formatter writer.Formatter
	done      atomic.Bool
}

func (ts *testingSink) Log(r record.Record) error {
	if ts.done.Load() {
		return nil
	}

	var b strings.Builder

	if err := ts.formatter.Format(&b, r); err != nil {
		return errors.Wrap(err, "cant format the record")
	}

	ts.t.Log(b.String())

	return nil
}

type testingLogger struct {
	log.Logger
	t testing.TB
}

func (tl *testingLogger) WithField(f record.Field) log.SugaredLogger {
	return &testingLogger{Logger: tl.Logger.WithField(f), t: tl.t}
}

func (tl *testingLogger) WithFields(fs ...record.Field) log.SugaredLogger {
	return &testingLogger{Logger: tl.Logger.WithFields(fs...), t: tl.t}
}
func (tl *testingLogger) WithContext(ctx context.Context) log.SugaredLogger {
	return &testingLogger{Logger: tl.Logger.WithContext(ctx), t: tl.t}
}

func (tl *testingLogger) WithError(err error) log.SugaredLogger {
	return &testingLogger{Logger: tl.Logger.WithError(err), t: tl.t}
}

func (tl *testingLogger) Fatal(vs ...interface{}) { tl.t.Fatal(vs...) }

func (tl *testingLogger) Fatalf(fmt string, vs ...interface{}) {
	tl.t.Fatalf(fmt, vs...)
}

package logtest

import (
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/upfluence/log/record"
)

// Entry is a record captured by a Sink. A logger reuses its records once
// logged, an Entry is a copy.
type Entry struct {
	Time    time.Time
	Level   record.Level
	Message string

	Fields []record.Field
	Errs   []error
}

// Field returns the value of the field k, the last one when it is set
// several times.
func (e Entry) Field(k string) (string, bool) {
	for _, f := range slices.Backward(e.Fields) {
		if f.GetKey() == k {
			return f.GetValue(), true
		}
	}

	return "", false
}

// Sink records the records logged, to assert them in a test. It is safe for
// concurrent use.
type Sink struct {
	mu      sync.Mutex
	entries []Entry
}

// NewSink returns an empty sink.
func NewSink() *Sink { return &Sink{} }

// Log records r.
func (s *Sink) Log(r record.Record) error {
	var b strings.Builder

	r.WriteFormatted(&b)

	e := Entry{
		Time:    r.Time(),
		Level:   r.Level(),
		Message: b.String(),
		Fields:  slices.Clone(r.Fields()),
		Errs:    slices.Clone(r.Errs()),
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.entries = append(s.entries, e)

	return nil
}

// Entries returns the records logged, in order.
func (s *Sink) Entries() []Entry {
	s.mu.Lock()
	defer s.mu.Unlock()

	return slices.Clone(s.entries)
}

// Reset drops the records logged.
func (s *Sink) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.entries = nil
}

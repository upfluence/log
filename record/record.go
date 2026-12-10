package record

import (
	"fmt"
	"io"
	"sync"
	"sync/atomic"
	"time"
)

type Level uint

const (
	Debug Level = iota
	Info
	Notice
	Warning
	Error
	Fatal
)

type Field interface {
	GetKey() string
	GetValue() string
}

// dedupFields drops the fields whose key is set again further in fs, so the
// last value of a key wins. fs is returned as is when its keys are unique,
// otherwise a new slice is allocated and fs is left untouched.
func dedupFields(fs []Field) []Field {
	if len(fs) < 2 {
		return fs
	}

	var (
		buf  [stackKeys]string
		keys = buf[:0]
	)

	if len(fs) > stackKeys {
		keys = make([]string, 0, len(fs))
	}

	for _, f := range fs {
		keys = append(keys, f.GetKey())
	}

	i := firstShadowed(keys)

	if i < 0 {
		return fs
	}

	res := make([]Field, i, len(fs)-1)
	copy(res, fs[:i])

	for j := i + 1; j < len(fs); j++ {
		if !isShadowed(keys, j) {
			res = append(res, fs[j])
		}
	}

	return res
}

// stackKeys is the number of fields whose keys dedupFields collects without
// allocating.
const stackKeys = 32

func firstShadowed(keys []string) int {
	for i := 0; i < len(keys)-1; i++ {
		if isShadowed(keys, i) {
			return i
		}
	}

	return -1
}

func isShadowed(keys []string, i int) bool {
	for _, k := range keys[i+1:] {
		if k == keys[i] {
			return true
		}
	}

	return false
}

type Context interface {
	Fields(Level) []Field
	Errs(Level) []error
}

type Record interface {
	Fields() []Field
	Errs() []error

	ID() uint64

	Time() time.Time
	Level() Level

	WriteFormatted(io.Writer)
	Args() []interface{}
}

type RecordFactory interface {
	Build(Context, Level, string, ...interface{}) Record
	Free(Record)
}

func NewFactory() RecordFactory {
	return &recordFactory{
		Pool: &sync.Pool{New: func() interface{} { return &record{} }},
	}
}

type recordFactory struct {
	*sync.Pool
}

var idCtr uint64

func (f *recordFactory) Free(r Record) {
	if v, ok := r.(*record); ok {
		f.Pool.Put(v)
	}
}

func (f *recordFactory) Build(ctx Context, l Level, fmt string, vs ...interface{}) Record {
	var r = f.Pool.Get().(*record)

	r.ctx = ctx
	r.id = atomic.AddUint64(&idCtr, 1)
	r.t = time.Now()
	r.l = l
	r.fmt = fmt
	r.vs = vs

	return r
}

type record struct {
	ctx Context

	id uint64
	t  time.Time
	l  Level

	fmt string
	vs  []interface{}
}

func (r *record) Fields() []Field     { return dedupFields(r.ctx.Fields(r.l)) }
func (r *record) Errs() []error       { return r.ctx.Errs(r.l) }
func (r *record) ID() uint64          { return r.id }
func (r *record) Time() time.Time     { return r.t }
func (r *record) Level() Level        { return r.l }
func (r *record) Args() []interface{} { return r.vs }

var space = []byte{' '}

func (r *record) WriteFormatted(w io.Writer) {
	if r.fmt == "" {
		for i, v := range r.vs {
			switch vv := v.(type) {
			case string:
				io.WriteString(w, vv)
			case []byte:
				w.Write(vv)
			default:
				fmt.Fprint(w, v)
			}

			if i != len(r.vs)-1 {
				w.Write(space)
			}
		}
		return
	}

	fmt.Fprintf(w, r.fmt, r.vs...)
}

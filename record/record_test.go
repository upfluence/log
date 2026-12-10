package record

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDedupFields(t *testing.T) {
	for _, tt := range []struct {
		name       string
		haveFields []Field
		want       []Field
	}{
		{
			name: "nil",
		},
		{
			name:       "single field",
			haveFields: []Field{StringField{Key: "a", Value: "1"}},
			want:       []Field{StringField{Key: "a", Value: "1"}},
		},
		{
			name: "unique keys",
			haveFields: []Field{
				StringField{Key: "a", Value: "1"},
				StringField{Key: "b", Value: "2"},
				StringField{Key: "c", Value: "3"},
			},
			want: []Field{
				StringField{Key: "a", Value: "1"},
				StringField{Key: "b", Value: "2"},
				StringField{Key: "c", Value: "3"},
			},
		},
		{
			name: "last value wins",
			haveFields: []Field{
				StringField{Key: "a", Value: "1"},
				StringField{Key: "b", Value: "2"},
				StringField{Key: "a", Value: "3"},
			},
			want: []Field{
				StringField{Key: "b", Value: "2"},
				StringField{Key: "a", Value: "3"},
			},
		},
		{
			name: "several duplicated keys",
			haveFields: []Field{
				StringField{Key: "a", Value: "1"},
				StringField{Key: "a", Value: "2"},
				StringField{Key: "b", Value: "1"},
				StringField{Key: "c", Value: "1"},
				StringField{Key: "a", Value: "3"},
				StringField{Key: "b", Value: "2"},
			},
			want: []Field{
				StringField{Key: "c", Value: "1"},
				StringField{Key: "a", Value: "3"},
				StringField{Key: "b", Value: "2"},
			},
		},
		{
			name: "same key with different types",
			haveFields: []Field{
				StringField{Key: "a", Value: "1"},
				Int64Field{Key: "a", Value: 2},
			},
			want: []Field{Int64Field{Key: "a", Value: 2}},
		},
		{
			name:       "more fields than the stack buffer",
			haveFields: buildFields(stackKeys+8, true),
			want:       buildFields(stackKeys+8, true)[1:],
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var have = append([]Field(nil), tt.haveFields...)

			got := dedupFields(have)

			assert.Equal(t, tt.want, got)
			assert.Equal(t, tt.haveFields, have)
		})
	}
}

func buildFields(n int, dup bool) []Field {
	var fs = make([]Field, n)

	for i := range fs {
		fs[i] = StringField{Key: fmt.Sprintf("key-%d", i), Value: "value"}
	}

	if dup {
		fs[n-1] = StringField{Key: "key-0", Value: "value"}
	}

	return fs
}

func BenchmarkDedupFields(b *testing.B) {
	for _, bb := range []struct {
		name string
		fs   []Field
	}{
		{name: "empty"},
		{name: "5 unique", fs: buildFields(5, false)},
		{name: "20 unique", fs: buildFields(20, false)},
		{name: "5 with duplicate", fs: buildFields(5, true)},
		{name: "20 with duplicate", fs: buildFields(20, true)},
		{name: "50 unique", fs: buildFields(50, false)},
	} {
		b.Run(bb.name, func(b *testing.B) {
			b.ReportAllocs()

			for i := 0; i < b.N; i++ {
				dedupFields(bb.fs)
			}
		})
	}
}

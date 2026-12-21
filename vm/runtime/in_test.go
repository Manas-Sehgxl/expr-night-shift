package runtime

import (
	"testing"

	"github.com/expr-lang/expr/internal/testify/require"
)

func TestInStructFields(t *testing.T) {
	type Embedded struct {
		Renamed int `expr:"promoted"`
		Plain   int
	}
	type Other struct {
		Field int `expr:"promoted"`
	}
	type container struct {
		*Embedded
		Renamed int `expr:"alias"`
		Hidden  int `expr:"-"`
		private int `expr:"privateAlias"`
		Empty   int `expr:""`
	}
	value := &container{Embedded: &Embedded{}}
	ambiguous := struct {
		Embedded
		Other
	}{}
	shadowed := struct {
		Embedded
		Other
		Direct int `expr:"promoted"`
	}{}
	for _, tt := range []struct {
		name  string
		value any
		want  bool
	}{
		{"alias", value, true},
		{"Renamed", value, false},
		{"promoted", value, true},
		{"Plain", value, true},
		{"Hidden", value, false},
		{"-", value, false},
		{"privateAlias", value, false},
		{"Empty", value, true},
		{"missing", value, false},
		{"promoted", ambiguous, false},
		{"promoted", shadowed, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, In(tt.name, tt.value))
		})
	}
}

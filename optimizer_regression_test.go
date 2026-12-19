package expr_test

import (
	"testing"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/internal/testify/assert"
	"github.com/expr-lang/expr/internal/testify/require"
)

func TestOptimizedFilterStructField(t *testing.T) {
	type Fields struct {
		Score int `expr:"score"`
	}
	type record struct{ Fields }
	env := struct{ Records []record }{
		Records: []record{{Fields{1}}, {Fields{2}}, {Fields{3}}},
	}

	for _, tt := range []struct {
		code string
		want int
	}{
		{`filter(Records, .score > 1)[0].score`, 2},
		{`filter(Records, .score > 1)[-1].score`, 3},
		{`first(filter(Records, .score > 1)).score`, 2},
		{`last(filter(Records, .score > 1)).score`, 3},
	} {
		t.Run(tt.code, func(t *testing.T) {
			program, err := expr.Compile(tt.code, expr.Env(env))
			require.NoError(t, err)

			got, err := expr.Run(program, env)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

package builtin_test

import (
	"testing"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/conf"
	"github.com/expr-lang/expr/internal/testify/assert"
	"github.com/expr-lang/expr/internal/testify/require"
)

func TestBuiltin_DisablePredicates(t *testing.T) {
	for _, tt := range []struct {
		name  string
		input string
		want  string
		opts  []expr.Option
	}{
		{"config", `all([1], # > 0)`, "all", []expr.Option{
			func(c *conf.Config) { c.Disabled["all"] = true },
		}},
		{"direct", `all([1], true)`, "all", []expr.Option{expr.DisableBuiltin("all")}},
		{"pipe", `[1] | map(# + 1)`, "map", []expr.Option{expr.DisableBuiltin("map")}},
		{"disable all", `sum([1])`, "sum", []expr.Option{expr.DisableAllBuiltins()}},
		{"qualified with override", `::all([1], # > 0)`, "all", []expr.Option{
			expr.DisableBuiltin("all"), expr.Env(map[string]any{"all": func() bool { return true }}),
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, err := expr.Compile(tt.input, tt.opts...)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "unknown name "+tt.want)
		})
	}
}

func TestBuiltin_DisabledPredicateReplacements(t *testing.T) {
	env := map[string]any{"all": func() bool { return true }}
	fn := expr.Function("all", func(...any) (any, error) { return true, nil }, new(func() bool))
	for _, tt := range []struct {
		name string
		env  any
		opt  expr.Option
	}{
		{"env", env, expr.Env(env)},
		{"function", nil, fn},
	} {
		t.Run(tt.name, func(t *testing.T) {
			program, err := expr.Compile(`all()`, tt.opt, expr.DisableBuiltin("all"))
			require.NoError(t, err)
			out, err := expr.Run(program, tt.env)
			require.NoError(t, err)
			assert.Equal(t, true, out)
		})
	}
}

func TestBuiltin_ReenablePredicate(t *testing.T) {
	program, err := expr.Compile(`all([1], # > 0)`, expr.DisableAllBuiltins(), expr.EnableBuiltin("all"))
	require.NoError(t, err)
	out, err := expr.Run(program, nil)
	require.NoError(t, err)
	assert.Equal(t, true, out)
}

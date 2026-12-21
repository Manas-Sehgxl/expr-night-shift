package builtin_test

import (
	"testing"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/conf"
	"github.com/expr-lang/expr/internal/testify/require"
)

func TestDisabledPredicateBuiltins(t *testing.T) {
	for _, tc := range []struct {
		input string
		name  string
		opt   expr.Option
	}{
		{`all([1], # > 0)`, "all", expr.DisableBuiltin("all")},
		{`[1] | map(# + 1)`, "map", expr.DisableAllBuiltins()},
		{`::sum([1])`, "sum", expr.DisableBuiltin("sum")},
		{`count([1], # > 0)`, "count", func(c *conf.Config) { c.Disabled["count"] = true }},
	} {
		t.Run(tc.input, func(t *testing.T) {
			_, err := expr.Compile(tc.input, tc.opt)
			require.ErrorContains(t, err, "unknown name "+tc.name)
		})
	}
}

func TestDisabledBuiltinResolution(t *testing.T) {
	env := map[string]any{
		"all": func(int) int { return 42 },
		"len": func(int) int { return 42 },
	}
	program, err := expr.Compile(`1 | all()`, expr.Env(env), expr.DisableBuiltin("all"))
	require.NoError(t, err)
	out, err := expr.Run(program, env)
	require.NoError(t, err)
	require.Equal(t, 42, out)

	_, err = expr.Compile(`::all(1)`, expr.Env(env), expr.DisableBuiltin("all"))
	require.ErrorContains(t, err, "unknown name all")
	_, err = expr.Compile(`::len(1)`, expr.Env(env), expr.DisableBuiltin("len"))
	require.ErrorContains(t, err, "unknown name len")

	program, err = expr.Compile(`::all([1], # > 0)`, expr.Env(env), expr.DisableAllBuiltins(), expr.EnableBuiltin("all"))
	require.NoError(t, err)
	out, err = expr.Run(program, env)
	require.NoError(t, err)
	require.Equal(t, true, out)
}

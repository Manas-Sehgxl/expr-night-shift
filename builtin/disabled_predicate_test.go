package builtin_test

import (
	"testing"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/internal/testify/require"
)

func TestDisablePredicateBuiltins(t *testing.T) {
	tests := []struct {
		name    string
		builtin string
		input   string
		option  expr.Option
		want    any
	}{
		{"direct", "any", `any([1], # > 0)`, expr.DisableBuiltin("any"), true},
		{"piped", "filter", `[1] | filter(# > 0)`, expr.DisableAllBuiltins(), []any{1}},
		{"qualified", "count", `::count([true, false])`, expr.DisableBuiltin("count"), 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := expr.Compile(tt.input, expr.Env(nil), tt.option)
			require.Error(t, err)

			program, err := expr.Compile(tt.input, expr.Env(nil), tt.option, expr.EnableBuiltin(tt.builtin))
			require.NoError(t, err)
			out, err := expr.Run(program, nil)
			require.NoError(t, err)
			require.Equal(t, tt.want, out)
		})
	}
}

func TestDisabledPredicateBuiltinFallsBackToRuntimeFunction(t *testing.T) {
	program, err := expr.Compile(`any(7)`, expr.DisableBuiltin("any"))
	require.NoError(t, err)

	out, err := expr.Run(program, map[string]any{"any": func(n int) int { return n * 2 }})
	require.NoError(t, err)
	require.Equal(t, 14, out)
}

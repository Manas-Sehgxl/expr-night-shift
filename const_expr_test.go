package expr_test

import (
	"errors"
	"testing"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/internal/testify/require"
)

func TestConstExprRegisteredFunction(t *testing.T) {
	type env struct{ Value string }
	var calls []any
	identity := expr.Function("identity", func(args ...any) (any, error) {
		calls = append(calls, args[0])
		return args[0], nil
	}, new(func(int) int), new(func(string) string))

	program, err := expr.Compile(`[identity(1), identity("constant"), identity(Value)]`,
		expr.Env(env{}), identity, expr.ConstExpr("identity"),
	)
	require.NoError(t, err)
	require.Equal(t, []any{1, "constant"}, calls)

	out, err := expr.Run(program, env{Value: "runtime"})
	require.NoError(t, err)
	require.Equal(t, []any{1, "constant", "runtime"}, out)
	require.Equal(t, []any{1, "constant", "runtime"}, calls)
}

func TestConstExprRegisteredFunctionWithoutEnv(t *testing.T) {
	want := errors.New("registered function failed")
	fail := expr.Function("fail", func(...any) (any, error) {
		return nil, want
	})

	_, err := expr.Compile(`fail()`, fail, expr.ConstExpr("fail"))
	require.Equal(t, want, err)
}

package expr_test

import (
	"errors"
	"testing"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/internal/testify/require"
)

func TestConstExprRegisteredFunction(t *testing.T) {
	type environment struct{ Value string }
	env := environment{Value: "runtime"}
	var calls []any
	identity := expr.Function("identity", func(args ...any) (any, error) {
		calls = append(calls, args[0])
		return args[0], nil
	}, new(func(int) int), new(func(string) string))

	program, err := expr.Compile(`[identity(42), identity("constant"), identity(Value)]`,
		expr.Env(env), identity, expr.ConstExpr("identity"))
	require.NoError(t, err)
	require.Equal(t, []any{42, "constant"}, calls)

	out, err := expr.Run(program, env)
	require.NoError(t, err)
	require.Equal(t, []any{42, "constant", "runtime"}, out)
	require.Equal(t, []any{42, "constant", "runtime"}, calls)
}

func TestConstExprRegisteredFunctionWithoutEnv(t *testing.T) {
	var calls int
	identity := expr.Function("identity", func(args ...any) (any, error) {
		calls++
		return args[0], nil
	})

	program, err := expr.Compile(`identity(nil)`, identity, expr.ConstExpr("identity"))
	require.NoError(t, err)
	require.Equal(t, 1, calls)

	out, err := expr.Run(program, nil)
	require.NoError(t, err)
	require.Nil(t, out)
	require.Equal(t, 1, calls)
}

func TestConstExprRegisteredFunctionError(t *testing.T) {
	want := errors.New("callback failed")
	fail := expr.Function("fail", func(...any) (any, error) {
		return nil, want
	})

	_, err := expr.Compile(`fail()`, fail, expr.ConstExpr("fail"))
	require.Equal(t, want, err)
}

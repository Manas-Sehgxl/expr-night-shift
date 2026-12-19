package expr_test

import (
	"reflect"
	"testing"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/internal/testify/require"
)

func TestAsKindNumericResult(t *testing.T) {
	for _, want := range []any{
		int(3), int8(3), int16(3), int32(3), int64(3),
		uint(3), uint8(3), uint16(3), uint32(3), uint64(3), uintptr(3),
		float32(3), float64(3),
	} {
		kind := reflect.TypeOf(want).Kind()
		t.Run(kind.String(), func(t *testing.T) {
			for _, optimize := range []bool{true, false} {
				program, err := expr.Compile("1 + 2", expr.AsKind(kind), expr.Optimize(optimize))
				require.NoError(t, err)
				got, err := expr.Run(program, nil)
				require.NoError(t, err)
				require.Equal(t, want, got)
			}
		})
	}
}

func TestAsKindNumericEnvironment(t *testing.T) {
	type namedInt32 int32
	for _, tt := range []struct {
		name string
		env  any
		want any
	}{
		{"float to integer", struct{ Value float64 }{3.75}, int32(3)},
		{"unsigned narrowing", struct{ Value uint64 }{1<<63 + 7}, uint32(7)},
		{"named exact kind", struct{ Value namedInt32 }{3}, namedInt32(3)},
		{"dynamic number", struct{ Value any }{3.75}, float32(3.75)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			kind := reflect.TypeOf(tt.want).Kind()
			program, err := expr.Compile("Value", expr.Env(tt.env), expr.AsKind(kind))
			require.NoError(t, err)
			got, err := expr.Run(program, tt.env)
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestAsKindNumericRejectsIncompatibleResults(t *testing.T) {
	for _, input := range []string{`"3"`, "true", "nil", "[3]"} {
		t.Run(input, func(t *testing.T) {
			_, err := expr.Compile(input, expr.AsKind(reflect.Int32))
			require.ErrorContains(t, err, "expected int32, but got")
		})
	}

	type env struct{ Value any }
	program, err := expr.Compile("Value", expr.Env(env{}), expr.AsKind(reflect.Int32))
	require.NoError(t, err)
	for _, value := range []any{"3", true, nil, []int{3}} {
		_, err := expr.Run(program, env{value})
		require.ErrorContains(t, err, "invalid operation: int32(")
	}

	_, err = expr.Compile("Value", expr.Env(env{}), expr.AsKind(reflect.Int32), expr.WarnOnAny())
	require.ErrorContains(t, err, "expected int32, but got")

	_, err = expr.Compile("3", expr.AsKind(reflect.String))
	require.ErrorContains(t, err, "expected string, but got int")
}

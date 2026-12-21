package expr_test

import (
	"reflect"
	"testing"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/internal/testify/require"
)

func TestAsKindNumeric(t *testing.T) {
	for _, want := range []any{
		int(3), int8(3), int16(3), int32(3), int64(3),
		uint(3), uint8(3), uint16(3), uint32(3), uint64(3), uintptr(3),
		float32(3), float64(3),
	} {
		kind := reflect.TypeOf(want).Kind()
		t.Run(kind.String(), func(t *testing.T) {
			program, err := expr.Compile("1 + 2", expr.AsKind(kind))
			require.NoError(t, err)
			got, err := expr.Run(program, nil)
			require.NoError(t, err)
			require.Equal(t, want, got)
		})
	}
}

func TestAsKindNumericRuntimeConversion(t *testing.T) {
	type env struct{ Value any }
	type count int32

	for _, tc := range []struct {
		name  string
		value any
		want  any
	}{
		{"float to signed", -5.5, int32(-5)},
		{"signed to unsigned", -1, uint8(255)},
		{"unsigned to floating point", uint64(1)<<63 | uint64(1)<<39 | 1, float32(0x1.000002p63)},
		{"unsigned to signed without precision loss", ^uint64(0) - 1, int32(-2)},
		{"named value of the requested kind", count(3), count(3)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			kind := reflect.TypeOf(tc.want).Kind()
			program, err := expr.Compile("Value", expr.Env(env{}), expr.AsKind(kind), expr.Optimize(false))
			require.NoError(t, err)
			got, err := expr.Run(program, env{Value: tc.value})
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestAsKindRejectsInvalidConversions(t *testing.T) {
	_, err := expr.Compile(`"1"`, expr.AsKind(reflect.Int32))
	require.EqualError(t, err, "expected int32, but got string")

	_, err = expr.Compile("1", expr.AsKind(reflect.String))
	require.EqualError(t, err, "expected string, but got int")

	type env struct{ Value any }
	_, err = expr.Compile("Value", expr.Env(env{}), expr.AsKind(reflect.Int32), expr.WarnOnAny())
	require.Error(t, err)

	program, err := expr.Compile("Value", expr.Env(env{}), expr.AsKind(reflect.Int32))
	require.NoError(t, err)
	for _, value := range []any{"1", true, nil} {
		_, err := expr.Run(program, env{Value: value})
		require.ErrorContains(t, err, "invalid operation: int32(")
	}
}

package expr_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/internal/testify/require"
)

func TestFloat32LiteralComparisons(t *testing.T) {
	value := float32(0.1)
	env := map[string]any{
		"value":    value,
		"pointer":  &value,
		"negative": -value,
		"large":    float32(16777216),
		"wide":     float64(0.1),
		"infinity": float32(math.Inf(1)),
	}
	tests := []struct {
		code string
		want bool
	}{
		{`value == 0.1`, true},
		{`0.1 == value`, true},
		{`value != 0.1`, false},
		{`value == 0.2`, false},
		{`value > 0.1`, false},
		{`0.1 < value`, false},
		{`value <= 0.1`, true},
		{`0.1 >= value`, true},
		{`-0.1 == negative`, true},
		{`pointer == +0.1`, true},
		{`large == 16777217`, true},
		{`wide == 0.1`, true},
		{`value == wide`, false},
		{`value == (0.1 + 0.0)`, false},
		{`infinity == 1e100`, false},
	}
	for _, tt := range tests {
		for _, optimize := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/optimize=%v", tt.code, optimize), func(t *testing.T) {
				program, err := expr.Compile(tt.code, expr.Env(env), expr.Optimize(optimize))
				require.NoError(t, err)
				got, err := expr.Run(program, env)
				require.NoError(t, err)
				require.Equal(t, tt.want, got)
			})
		}
	}
}

func TestFloat32LiteralComparisonOperatorOverride(t *testing.T) {
	env := map[string]any{
		"value": float32(0.1),
		"eq":    func(_ float32, literal float64) bool { return literal == 0.1 },
	}
	program, err := expr.Compile(`value == 0.1`, expr.Env(env), expr.Operator("==", "eq"))
	require.NoError(t, err)
	got, err := expr.Run(program, env)
	require.NoError(t, err)
	require.Equal(t, true, got)
}

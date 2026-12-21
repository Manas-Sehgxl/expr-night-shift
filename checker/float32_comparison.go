package checker

import (
	"math"
	"reflect"

	"github.com/expr-lang/expr/ast"
	"github.com/expr-lang/expr/checker/nature"
)

// float32Comparisons gives a numeric literal the precision of its float32 peer
// without changing comparisons between two independently typed values.
type float32Comparisons struct {
	cache *nature.Cache
}

func (v float32Comparisons) Visit(node *ast.Node) {
	binary, ok := (*node).(*ast.BinaryNode)
	if !ok {
		return
	}
	switch binary.Operator {
	case "==", "!=", "<", "<=", ">", ">=":
		left := binary.Left.Nature().Deref(v.cache)
		right := binary.Right.Nature().Deref(v.cache)
		if left.IsFloat && left.Kind == reflect.Float32 {
			narrowFloat32Literal(&binary.Right)
		} else if right.IsFloat && right.Kind == reflect.Float32 {
			narrowFloat32Literal(&binary.Left)
		}
	}
}

func narrowFloat32Literal(node *ast.Node) {
	literal := *node
	negative := false
	for {
		unary, ok := literal.(*ast.UnaryNode)
		if !ok {
			break
		}
		switch unary.Operator {
		case "-":
			negative = !negative
		case "+":
		default:
			return
		}
		literal = unary.Node
	}

	var value float32
	switch n := literal.(type) {
	case *ast.FloatNode:
		value = float32(n.Value)
		// Keep the wider comparison if rounding would turn a finite literal into infinity.
		if math.IsInf(float64(value), 0) {
			return
		}
	case *ast.IntegerNode:
		value = float32(n.Value)
	default:
		return
	}
	if negative {
		value = -value
	}
	constant := &ast.ConstantNode{Value: value}
	constant.SetType(reflect.TypeOf(value))
	ast.Patch(node, constant)
}

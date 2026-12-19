package expr_test

import (
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/expr-lang/expr"
)

func TestExprConstExprPanicsIfFunctionWasDefinedWith_809(t *testing.T) {
	type MyEnv struct{ Value string }
	type result struct {
		stage  string
		panic  any
		output any
		err    error
	}

	done := make(chan result, 1)
	go func() {
		r := result{stage: "compile"}
		defer func() {
			r.panic = recover()
			done <- r
		}()

		identity := func(x any) any { return x }
		program, err := expr.Compile(`[identity(1), identity(Value)]`,
			expr.Env(MyEnv{}),
			expr.Function("identity", func(params ...any) (any, error) {
				return identity(params[0]), nil
			}, identity),
			expr.ConstExpr("identity"),
		)
		if err != nil {
			r.err = err
			return
		}
		r.stage = "run"
		r.output, r.err = expr.Run(program, MyEnv{Value: "thing"})
	}()

	select {
	case r := <-done:
		if r.panic != nil {
			if r.stage == "compile" && r.panic == fmt.Sprintf("cannot fetch identity from %T", MyEnv{}) {
				t.Fatalf("CASEFILE_BUG: ConstExpr looked for identity in the struct environment instead of using the function registered by expr.Function: %v", r.panic)
			}
			t.Fatalf("unexpected panic during %s: %v", r.stage, r.panic)
		}
		if r.err != nil {
			t.Fatalf("%s failed: %v", r.stage, r.err)
		}
		if want := []any{1, "thing"}; !reflect.DeepEqual(r.output, want) {
			t.Fatalf("got %#v, want %#v", r.output, want)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out compiling or running the expression")
	}
}

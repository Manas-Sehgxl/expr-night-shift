package expr_test

import (
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/expr-lang/expr"
)

func TestExprConstExprPanicsIfFunctionWasDefinedWith_809(t *testing.T) {
	type myEnv struct{ Value string }
	type result struct {
		phase    string
		panicked any
		output   any
		err      error
	}

	done := make(chan result, 1)
	go func() {
		r := result{phase: "compile"}
		defer func() {
			r.panicked = recover()
			done <- r
		}()

		identity := func(x any) any { return x }
		program, err := expr.Compile(`[identity(1), identity(Value)]`,
			expr.Env(myEnv{}),
			expr.Function("identity", func(params ...any) (any, error) {
				return identity(params[0]), nil
			}, identity),
			expr.ConstExpr("identity"),
		)
		if err != nil {
			r.err = err
			return
		}
		r.phase = "run"
		r.output, r.err = expr.Run(program, myEnv{Value: "thing"})
	}()

	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	select {
	case r := <-done:
		if r.panicked != nil {
			if r.phase == "compile" && r.panicked == fmt.Sprintf("cannot fetch identity from %T", myEnv{}) {
				t.Fatalf("CASEFILE_BUG: ConstExpr looked up identity in the struct environment despite its registration with expr.Function: %v", r.panicked)
			}
			t.Fatalf("unexpected %s panic: %v", r.phase, r.panicked)
		}
		if r.err != nil {
			t.Fatalf("unexpected %s error: %v", r.phase, r.err)
		}
		if want := []any{1, "thing"}; !reflect.DeepEqual(r.output, want) {
			t.Fatalf("got %#v, want %#v", r.output, want)
		}
	case <-timer.C:
		t.Fatal("timed out waiting for expression compilation and execution")
	}
}

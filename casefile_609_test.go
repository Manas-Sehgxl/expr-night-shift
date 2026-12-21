package expr_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/expr-lang/expr"
)

func TestCastIntegerNodeToFloat32InOperationsLikeF32_609(t *testing.T) {
	type Env struct{ Number float32 }
	const code = `Number == 12.34`

	type result struct {
		value interface{}
		err   error
	}
	done := make(chan result, 1)
	go func() {
		var r result
		defer func() {
			if p := recover(); p != nil {
				r.err = fmt.Errorf("panic evaluating %q: %v", code, p)
			}
			done <- r
		}()

		program, err := expr.Compile(code, expr.Env(Env{}))
		if err != nil {
			r.err = fmt.Errorf("compile %q: %w", code, err)
			return
		}
		r.value, err = expr.Run(program, Env{Number: 12.34})
		if err != nil {
			r.err = fmt.Errorf("run %q: %w", code, err)
		}
	}()

	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	select {
	case r := <-done:
		if r.err != nil {
			t.Fatal(r.err)
		}
		got, ok := r.value.(bool)
		if !ok {
			t.Fatalf("%q returned %T, want bool", code, r.value)
		}
		if !got {
			t.Fatalf("CASEFILE_BUG: %q returned false with Number set to float32(12.34); want true", code)
		}
	case <-timer.C:
		t.Fatalf("timed out compiling or evaluating %q", code)
	}
}

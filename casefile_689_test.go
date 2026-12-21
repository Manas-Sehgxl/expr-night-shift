package expr_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/expr-lang/expr"
)

func TestExprAsKindNotWork_689(t *testing.T) {
	type outcome struct {
		value      interface{}
		compileErr error
		runErr     error
		aborted    bool
		panicValue interface{}
	}
	done := make(chan outcome, 1)
	go func() {
		result := outcome{aborted: true}
		defer func() {
			result.panicValue = recover()
			done <- result
		}()

		program, err := expr.Compile("1", expr.AsKind(reflect.Int32))
		result.compileErr = err
		if err == nil {
			result.value, result.runErr = expr.Run(program, nil)
		}
		result.aborted = false
	}()

	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	select {
	case result := <-done:
		if result.aborted {
			t.Fatalf("compile or run did not return normally (recovered: %v)", result.panicValue)
		}
		if result.compileErr != nil {
			if result.compileErr.Error() == "expected int32, but got int" {
				t.Fatalf("CASEFILE_BUG: Compile(\"1\", AsKind(Int32)) rejected the literal: %v", result.compileErr)
			}
			t.Fatalf("unexpected compile error: %v", result.compileErr)
		}
		if result.runErr != nil {
			t.Fatalf("unexpected run error: %v", result.runErr)
		}
		if got, ok := result.value.(int32); !ok || got != 1 {
			t.Fatalf("got %v (%T), want int32(1)", result.value, result.value)
		}
	case <-timer.C:
		t.Fatal("timed out compiling or running the expression")
	}
}

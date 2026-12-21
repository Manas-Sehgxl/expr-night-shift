package expr_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/expr-lang/expr"
)

func TestExprDisableFunctionsAreNotWorking_841(t *testing.T) {
	const query = `all(sandboxes, .Name startsWith 'frontend')`
	env := map[string]interface{}{
		"sandboxes": []struct{ Name string }{{Name: "backend"}},
	}

	type result struct {
		setupErr   error
		compileErr error
	}
	check := func() result {
		program, err := expr.Compile(query, expr.Env(env))
		if err != nil {
			return result{setupErr: fmt.Errorf("compile with all enabled: %w", err)}
		}
		value, err := expr.Run(program, env)
		if err != nil {
			return result{setupErr: fmt.Errorf("run with all enabled: %w", err)}
		}
		if b, ok := value.(bool); !ok || b {
			return result{setupErr: fmt.Errorf("with all enabled, got %v (%T), want false", value, value)}
		}
		_, err = expr.Compile(query, expr.Env(env), expr.DisableBuiltin("all"))
		return result{compileErr: err}
	}

	done := make(chan result, 1)
	go func() {
		completed := false
		defer func() {
			if !completed {
				done <- result{setupErr: fmt.Errorf("expression check panicked or exited early: %v", recover())}
			}
		}()
		r := check()
		completed = true
		done <- r
	}()

	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	select {
	case r := <-done:
		if r.setupErr != nil {
			t.Fatal(r.setupErr)
		}
		if r.compileErr == nil {
			t.Fatal("CASEFILE_BUG: expr.Compile accepted all(sandboxes, .Name startsWith 'frontend') after all was disabled")
		}
	case <-timer.C:
		t.Fatal("timed out checking expression compilation")
	}
}

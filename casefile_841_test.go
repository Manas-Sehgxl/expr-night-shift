package expr_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/conf"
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
	done := make(chan result, 1)
	go func() {
		var r result
		finished := false
		defer func() {
			if !finished {
				r.setupErr = fmt.Errorf("unexpected panic or abort: %v", recover())
			}
			done <- r
		}()

		if _, err := expr.Compile(query, expr.Env(env)); err != nil {
			r.setupErr = fmt.Errorf("compile with all enabled: %w", err)
		} else {
			_, r.compileErr = expr.Compile(query, expr.Env(env), expr.Option(func(c *conf.Config) {
				c.Disabled["all"] = true
			}))
		}
		finished = true
	}()

	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	select {
	case r := <-done:
		if r.setupErr != nil {
			t.Fatal(r.setupErr)
		}
		if r.compileErr == nil {
			t.Fatal("CASEFILE_BUG: expr.Compile accepted a call to all after the built-in was disabled")
		}
	case <-timer.C:
		t.Fatal("timed out waiting for expr.Compile")
	}
}

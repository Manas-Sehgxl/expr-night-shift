package casefile_repro

import (
	"fmt"
	"testing"
	"time"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/conf"
)

func TestReportedRegression(t *testing.T) {
	type result struct {
		bug bool
		err error
	}
	done := make(chan result, 1)
	go func() {
		r := result{err: fmt.Errorf("expression check did not complete")}
		defer func() {
			if p := recover(); p != nil {
				r = result{err: fmt.Errorf("expression check panicked: %v", p)}
			}
			done <- r
		}()

		const query = `all(sandboxes, .Name startsWith 'frontend')`
		env := map[string]interface{}{
			"sandboxes": []struct{ Name string }{{Name: "backend"}},
		}
		check := func() result {
			control, err := expr.Compile(query, expr.Env(env))
			if err != nil {
				return result{err: fmt.Errorf("compile with all enabled: %w", err)}
			}
			out, err := expr.Run(control, env)
			if err != nil || out != false {
				return result{err: fmt.Errorf("run with all enabled: got %#v, %v; want false, nil", out, err)}
			}

			program, err := expr.Compile(query, expr.Env(env), expr.Option(func(c *conf.Config) {
				c.Disabled["all"] = true
			}))
			if err != nil {
				return result{}
			}
			out, err = expr.Run(program, env)
			if err != nil || out != false {
				return result{err: fmt.Errorf("compile unexpectedly succeeded, but run got %#v, %v; want the reported false, nil", out, err)}
			}
			return result{bug: true}
		}
		r = check()
	}()

	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	select {
	case r := <-done:
		if r.err != nil {
			t.Fatal(r.err)
		}
		if r.bug {
			t.Fatal("CASEFILE_BUG: expr.Compile accepted the disabled all builtin and the expression evaluated to false; want a compile error")
		}
	case <-timer.C:
		t.Fatal("timed out checking the all builtin")
	}
}

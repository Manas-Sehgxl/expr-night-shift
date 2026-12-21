package expr_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/expr-lang/expr"
)

func TestInOperatorOnAStructDoesnTRespect_990(t *testing.T) {
	type Outer struct {
		Inner map[string]struct{} `expr:"bar"`
	}
	type Env struct {
		Outer Outer `expr:"foo"`
	}
	env := Env{}

	eval := func(source string) (interface{}, error) {
		program, err := expr.Compile(source, expr.Env(env))
		if err != nil {
			return nil, fmt.Errorf("compile %q: %w", source, err)
		}
		value, err := expr.Run(program, env)
		if err != nil {
			return nil, fmt.Errorf("run %q: %w", source, err)
		}
		return value, nil
	}

	type result struct {
		byTag, byGoName bool
		err             error
	}
	check := func() result {
		value, err := eval(`foo.bar`)
		if err != nil {
			return result{err: err}
		}
		if m, ok := value.(map[string]struct{}); !ok || len(m) != 0 {
			return result{err: fmt.Errorf("foo.bar = %#v (%T), want an empty map[string]struct{}", value, value)}
		}
		if _, err := expr.Compile(`foo.Inner`, expr.Env(env)); err == nil {
			return result{err: fmt.Errorf("foo.Inner compiled; want a compilation error")}
		}

		var membership [2]bool
		for i, source := range []string{`"bar" in foo`, `"Inner" in foo`} {
			value, err := eval(source)
			if err != nil {
				return result{err: err}
			}
			b, ok := value.(bool)
			if !ok {
				return result{err: fmt.Errorf("%s = %#v (%T), want a bool", source, value, value)}
			}
			membership[i] = b
		}
		return result{byTag: membership[0], byGoName: membership[1]}
	}

	done := make(chan result, 1)
	go func() {
		completed := false
		defer func() {
			if !completed {
				done <- result{err: fmt.Errorf("evaluation aborted (panic: %v)", recover())}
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
		if r.err != nil {
			t.Fatal(r.err)
		}
		if !r.byTag && r.byGoName {
			t.Fatal(`CASEFILE_BUG: "bar" in foo = false and "Inner" in foo = true; struct membership uses the Go field name instead of the expr tag`)
		}
		if !r.byTag || r.byGoName {
			t.Fatalf(`unexpected membership: "bar" in foo = %t, "Inner" in foo = %t; want true, false`, r.byTag, r.byGoName)
		}
	case <-timer.C:
		t.Fatal("timed out checking struct membership and field access")
	}
}

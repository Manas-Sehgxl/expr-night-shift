package expr_test

import (
	"fmt"
	"strings"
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

	guarded := func(input string, run bool) (any, error) {
		t.Helper()
		type result struct {
			value    any
			err      error
			panicked bool
			panicVal any
		}
		done := make(chan result, 1)
		go func() {
			r := result{panicked: true}
			defer func() {
				r.panicVal = recover()
				done <- r
			}()
			program, err := expr.Compile(input, expr.Env(env))
			r.err = err
			if err == nil && run {
				r.value, r.err = expr.Run(program, env)
			}
			r.panicked = false
		}()
		timer := time.NewTimer(5 * time.Second)
		defer timer.Stop()
		select {
		case r := <-done:
			if r.panicked {
				t.Fatalf("%s panicked: %v", input, r.panicVal)
			}
			return r.value, r.err
		case <-timer.C:
			t.Fatalf("timed out evaluating %s", input)
			return nil, nil
		}
	}

	value, err := guarded(`foo.bar`, true)
	if err != nil {
		t.Fatalf("foo.bar: %v", err)
	}
	if m, ok := value.(map[string]struct{}); !ok || len(m) != 0 {
		t.Fatalf("foo.bar = %#v; want an empty map[string]struct{}", value)
	}
	if _, err := guarded(`foo.Inner`, false); err == nil || !strings.Contains(err.Error(), "has no field Inner") {
		t.Fatalf("compiling foo.Inner: got %v; want a missing-field error", err)
	}

	membership := func(input string) bool {
		t.Helper()
		value, err := guarded(input, true)
		if err != nil {
			t.Fatalf("%s: %v", input, err)
		}
		b, ok := value.(bool)
		if !ok {
			t.Fatalf("%s returned %T; want bool", input, value)
		}
		return b
	}
	bar := membership(`"bar" in foo`)
	inner := membership(`"Inner" in foo`)
	if !bar || inner {
		detail := fmt.Sprintf(`"bar" in foo = %t, "Inner" in foo = %t; want true, false`, bar, inner)
		if !bar && inner {
			t.Fatalf("CASEFILE_BUG: struct membership uses the Go field name instead of the expr tag: %s", detail)
		}
		t.Fatal(detail)
	}
}

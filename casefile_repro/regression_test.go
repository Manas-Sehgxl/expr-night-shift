package casefile_repro

import (
	"strings"
	"testing"
	"time"

	"github.com/expr-lang/expr"
)

func TestReportedRegression(t *testing.T) {
	type Rec struct{ X int }
	type Env struct{ L []Rec }
	env := Env{L: []Rec{{1}, {2}}}

	type result struct {
		value      interface{}
		compileErr error
		runErr     error
		panicked   bool
		panicValue interface{}
	}

	const nilDereference = "runtime error: invalid memory address or nil pointer dereference"
	var affected []string
	for _, tc := range []struct {
		src           string
		want          int
		unoptimized   bool
		filterRewrite bool
	}{
		{src: "find(L, true).X", want: 1},
		{src: "findLast(L, true).X", want: 2},
		{src: "filter(L, true)[0].X", want: 1, unoptimized: true},
		{src: "filter(L, true)[0].X", want: 1, filterRewrite: true},
		{src: "filter(L, true)[-1].X", want: 2, filterRewrite: true},
	} {
		done := make(chan result, 1)
		go func(src string, unoptimized bool) {
			r := result{panicked: true}
			defer func() {
				r.panicValue = recover()
				done <- r
			}()

			options := []expr.Option{expr.Env(Env{})}
			if unoptimized {
				options = append(options, expr.Optimize(false))
			}
			program, err := expr.Compile(src, options...)
			r.compileErr = err
			if err == nil {
				r.value, r.runErr = expr.Run(program, env)
			}
			r.panicked = false
		}(tc.src, tc.unoptimized)

		timer := time.NewTimer(5 * time.Second)
		var r result
		select {
		case r = <-done:
			timer.Stop()
		case <-timer.C:
			t.Fatalf("%q (optimization disabled: %t) timed out during compile or run", tc.src, tc.unoptimized)
		}
		if r.panicked {
			t.Fatalf("%q (optimization disabled: %t) panicked: %v", tc.src, tc.unoptimized, r.panicValue)
		}
		if r.compileErr != nil {
			message := r.compileErr.Error()
			firstLine := strings.SplitN(message, "\n", 2)[0]
			if tc.filterRewrite && firstLine == nilDereference &&
				strings.Contains(message, "(*structData).structField(") &&
				strings.Contains(message, "(*compiler).MemberNode(") {
				affected = append(affected, tc.src)
				continue
			}
			t.Fatalf("%q (optimization disabled: %t) failed to compile: %v", tc.src, tc.unoptimized, r.compileErr)
		}
		if r.runErr != nil {
			t.Fatalf("%q (optimization disabled: %t) failed to run: %v", tc.src, tc.unoptimized, r.runErr)
		}
		if got, ok := r.value.(int); !ok || got != tc.want {
			t.Fatalf("%q (optimization disabled: %t) returned %v (%T), want %d (int)", tc.src, tc.unoptimized, r.value, r.value, tc.want)
		}
	}
	if len(affected) > 0 {
		t.Fatalf("CASEFILE_BUG: compiling %s with default optimization dereferenced a nil pointer during struct field lookup; want integer results for both filter indices", strings.Join(affected, ", "))
	}
}

package runtime

import (
	"testing"

	"github.com/expr-lang/expr/internal/testify/require"
)

func TestInStructFieldNames(t *testing.T) {
	type Left struct {
		Renamed int `expr:"left"`
		Plain   int
		Empty   int `expr:""`
		Hidden  int `expr:"-"`
		private int `expr:"privateAlias"`
	}
	type Right struct {
		Renamed int `expr:"right"`
	}
	type Both struct {
		Left
		Right
	}
	type Shadowed struct {
		Left
		Renamed int `expr:"outer"`
	}
	type Duplicate struct{ Left }
	type Deeper struct{ Left }
	type Diamond struct {
		Duplicate
		Deeper
	}
	type Uneven struct {
		Left
		Duplicate
	}
	type Ambiguous struct {
		Left
		Duplicate struct{} `expr:"left"`
		Other     struct{} `expr:"left"`
	}
	type Recursive struct{ *Recursive }
	type fieldName string

	tests := []struct {
		name   string
		needle any
		input  any
		want   bool
	}{
		{"tag", "left", Left{}, true},
		{"renamed Go name", "Renamed", Left{}, false},
		{"untagged", "Plain", Left{}, true},
		{"empty tag", "Empty", Left{}, true},
		{"empty name", "", Left{}, false},
		{"hidden", "Hidden", Left{}, false},
		{"skip marker", "-", Left{}, false},
		{"unexported", "privateAlias", Left{}, false},
		{"pointer and defined string", fieldName("left"), &Left{}, true},
		{"nil pointer", "left", (*Left)(nil), false},
		{"first promoted alias", "left", Both{}, true},
		{"second promoted alias", "right", Both{}, true},
		{"Go shadowing does not hide alias", "left", Shadowed{}, true},
		{"shallower promoted field wins", "left", Uneven{}, true},
		{"same field promoted twice", "left", Diamond{}, false},
		{"ambiguous alias", "left", Ambiguous{}, false},
		{"missing field in recursive type", "missing", Recursive{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, In(tt.needle, tt.input))
		})
	}
}

func TestFetchStructFieldAliases(t *testing.T) {
	type Left struct {
		Value int `expr:"left"`
	}
	type Right struct {
		Value int `expr:"right"`
	}
	input := struct {
		Left
		Right
	}{Left{1}, Right{2}}
	require.Equal(t, 1, Fetch(input, "left"))
	require.Equal(t, 2, Fetch(input, "right"))
}

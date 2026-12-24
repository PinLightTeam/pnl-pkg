package slice

import (
	"reflect"
	"testing"
)

func TestUniqueValues(t *testing.T) {
	for _, tc := range []struct {
		name     string
		in, want []int
	}{
		{"nil", nil, nil}, {"empty", []int{}, nil}, {"ordered", []int{3, 1, 3, 0, 1, 2}, []int{3, 1, 0, 2}}, {"identical", []int{4, 4, 4}, []int{4}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := append([]int(nil), tc.in...)
			if got := UniqueValues(tc.in); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
			if len(tc.in) > 0 && !reflect.DeepEqual(tc.in, before) {
				t.Fatal("input mutated")
			}
		})
	}
	if got := UniqueValues([]string{"a", "b", "a"}); !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Fatal(got)
	}
}

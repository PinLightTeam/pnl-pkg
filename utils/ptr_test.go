package utils

import "testing"

func TestPtr(t *testing.T) {
	p := Ptr(42)
	q := Ptr(42)
	if *p != 42 || p == q {
		t.Fatalf("Ptr must return independent pointers: %p %p", p, q)
	}
	*p = 7
	if *q != 42 {
		t.Fatal("pointers alias")
	}
	if *Ptr("") != "" {
		t.Fatal("zero value was changed")
	}
}

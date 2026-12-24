package numbers

import (
	"math"
	"testing"
)

func TestFormatNumber(t *testing.T) {
	for _, tc := range []struct {
		in   int64
		want string
	}{{0, "0"}, {999, "999"}, {1000, "1.0 K"}, {1500, "1.5 K"}, {999999, "1000.0 K"}, {1000000, "1.0 M"}, {1250000, "1.2 M"}, {-7, "-7"}, {-1500, "-1.5 K"}, {-2000000, "-2.0 M"}} {
		if got := FormatNumber(tc.in); got != tc.want {
			t.Errorf("FormatNumber(%d)=%q, want %q", tc.in, got, tc.want)
		}
	}
}
func TestIsUniqueElement(t *testing.T) {
	for _, tc := range []struct {
		in   []uint
		want bool
	}{{nil, true}, {[]uint{}, true}, {[]uint{0}, true}, {[]uint{2, 1, 0}, true}, {[]uint{0, 1, 0}, false}} {
		if got := IsUniqueElement(tc.in); got != tc.want {
			t.Errorf("IsUniqueElement(%v)=%v", tc.in, got)
		}
	}
}
func TestPercentZeroTotal(t *testing.T) {
	if !math.IsNaN(Percent(0, 0)) {
		t.Fatal("0/0 must remain NaN")
	}
	if !math.IsInf(Percent(1, 0), 1) {
		t.Fatal("positive/0 must remain +Inf")
	}
}

package date

import (
	"errors"
	"reflect"
	"testing"
	"time"
	_ "time/tzdata"
)

func TestParsePeriod(t *testing.T) {
	for _, p := range []Period{Week, Month, Year, AllTime} {
		got, err := ParsePeriod(string(p))
		if err != nil || got != p {
			t.Fatalf("ParsePeriod(%q)=%q,%v", p, got, err)
		}
		if p.IsAllTime() != (p == AllTime) {
			t.Fatal(p)
		}
	}
	for _, s := range []string{"", "all", "Week", " week", "day"} {
		if _, err := ParsePeriod(s); !errors.Is(err, ErrInvalidPeriod) {
			t.Errorf("ParsePeriod(%q)=%v", s, err)
		}
	}
}
func TestResolve(t *testing.T) {
	loc := time.FixedZone("UTC+3", 3*60*60)
	now := time.Date(2024, 3, 3, 22, 30, 0, 0, time.UTC) // Monday in local time.
	for _, tc := range []struct {
		p                      Period
		current, end, previous string
	}{
		{Week, "2024-03-04", "2024-03-11", "2024-02-26"},
		{Month, "2024-03-01", "2024-04-01", "2024-02-01"},
		{Year, "2024-01-01", "2025-01-01", "2023-01-01"},
	} {
		t.Run(string(tc.p), func(t *testing.T) {
			r, err := Resolve(tc.p, now, loc)
			if err != nil {
				t.Fatal(err)
			}
			start, end := r.Current()
			prev, prevEnd := r.Previous()
			if start == nil || end == nil || prev == nil || prevEnd == nil {
				t.Fatal("missing bounds")
			}
			for _, pair := range []struct {
				got  *time.Time
				want string
			}{{start, tc.current}, {end, tc.end}, {prev, tc.previous}, {prevEnd, tc.current}} {
				want, e := time.ParseInLocation("2006-01-02", pair.want, loc)
				if e != nil {
					t.Fatal(e)
				}
				if !pair.got.Equal(want) || pair.got.Location() != loc {
					t.Errorf("got %v, want %v", pair.got, want)
				}
			}
			if r.Period() != tc.p || r.IsAllTime() {
				t.Fatal("incorrect period")
			}
			q, e := (Query{string(tc.p)}).Resolve(now, loc)
			if e != nil || !reflect.DeepEqual(q, r) {
				t.Fatalf("Query.Resolve differs: %v", e)
			}
		})
	}
}
func TestResolveAllTimeAndInvalid(t *testing.T) {
	r, err := Resolve(AllTime, time.Now(), nil)
	if err != nil || !r.IsAllTime() || r.Period() != AllTime {
		t.Fatalf("%+v %v", r, err)
	}
	a, b := r.Current()
	c, d := r.Previous()
	if a != nil || b != nil || c != nil || d != nil {
		t.Fatal("allTime must be unbounded")
	}
	if _, err = Resolve(Period("bad"), time.Now(), nil); !errors.Is(err, ErrInvalidPeriod) {
		t.Fatal(err)
	}
	if _, err = (Query{"bad"}).Resolve(time.Now(), nil); !errors.Is(err, ErrInvalidPeriod) {
		t.Fatal(err)
	}
	r, err = Resolve(Week, time.Now(), nil)
	if err != nil {
		t.Fatal(err)
	}
	a, _ = r.Current()
	if a.Location() != time.Local {
		t.Fatal("nil location must use Local")
	}
}
func TestResolveCalendarEdges(t *testing.T) {
	for _, tc := range []struct {
		name             string
		p                Period
		now, first, last string
	}{
		{"Sunday", Week, "2024-03-03", "2024-02-26", "2024-03-04"},
		{"year crossing", Week, "2023-01-01", "2022-12-26", "2023-01-02"},
		{"leap February", Month, "2024-02-29", "2024-02-01", "2024-03-01"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now, _ := time.Parse("2006-01-02", tc.now)
			r, err := Resolve(tc.p, now, time.UTC)
			if err != nil {
				t.Fatal(err)
			}
			a, b := r.Current()
			if a.Format("2006-01-02") != tc.first || b.Format("2006-01-02") != tc.last {
				t.Fatalf("%v %v", a, b)
			}
		})
	}
	t.Run("DST week uses calendar days", func(t *testing.T) {
		loc, err := time.LoadLocation("America/New_York")
		if err != nil {
			t.Fatal(err)
		}
		r, err := Resolve(Week, time.Date(2024, 3, 10, 12, 0, 0, 0, loc), loc)
		if err != nil {
			t.Fatal(err)
		}
		a, b := r.Current()
		if b.Sub(*a) != 167*time.Hour || a.Hour() != 0 || b.Hour() != 0 {
			t.Fatalf("unexpected DST bounds %v %v", a, b)
		}
	})
}
func TestGetMonthsName(t *testing.T) {
	got := GetMonthsName()
	want := [12]string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}
	if got != want {
		t.Fatal(got)
	}
}

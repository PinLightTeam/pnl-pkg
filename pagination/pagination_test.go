package pagination

import (
	"errors"
	"reflect"
	"testing"
)

func TestParamsApplyDefaults(t *testing.T) {
	cfg := NewConfig(20, 5, 50)
	for _, tc := range []struct {
		name     string
		in, want Params
	}{
		{"zero", Params{}, Params{1, 20}}, {"negative", Params{-1, -3}, Params{1, 20}}, {"minimum", Params{2, 1}, Params{2, 5}}, {"maximum", Params{3, 51}, Params{3, 50}}, {"valid", Params{4, 30}, Params{4, 30}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := tc.in
			p.ApplyDefaults(cfg)
			if p != tc.want {
				t.Errorf("got %+v, want %+v", p, tc.want)
			}
			p.ApplyDefaults(cfg)
			if p != tc.want {
				t.Fatal("defaults not idempotent")
			}
		})
	}
	p := Params{}
	p.Defaults()
	if p != (Params{1, DefaultConfig.DefaultPageSize}) {
		t.Fatal(p)
	}
}
func TestParamsValidate(t *testing.T) {
	cfg := NewConfig(20, 5, 50)
	for _, tc := range []struct {
		p    Params
		want error
	}{{Params{0, 10}, ErrInvalidPage}, {Params{-1, 10}, ErrInvalidPage}, {Params{1, 0}, ErrInvalidPageSize}, {Params{1, -1}, ErrInvalidPageSize}, {Params{1, 4}, ErrPageSizeTooSmall}, {Params{1, 51}, ErrPageSizeTooLarge}, {Params{1, 5}, nil}, {Params{1, 50}, nil}} {
		if err := tc.p.Validate(cfg); !errors.Is(err, tc.want) {
			t.Errorf("Validate(%+v)=%v, want %v", tc.p, err, tc.want)
		}
	}
}
func TestParamsSQL(t *testing.T) {
	for _, p := range []Params{{1, 10}, {3, 20}} {
		offset, limit := p.ForSql()
		if offset != p.PageSize*(p.Page-1) || limit != p.PageSize || offset != p.Offset() || limit != p.Limit() {
			t.Fatalf("incorrect SQL pagination: %d %d", offset, limit)
		}
	}
}
func TestNewResponse(t *testing.T) {
	for _, tc := range []struct {
		name       string
		page, size int
		total      int64
		pages      int
		next, prev bool
	}{
		{"empty", 1, 10, 0, 0, false, false}, {"first", 1, 10, 21, 3, true, false}, {"middle", 2, 10, 21, 3, true, true}, {"last", 3, 10, 21, 3, false, true}, {"exact", 2, 10, 20, 2, false, true}, {"zero size", 1, 0, 20, 0, false, false}, {"negative size", 1, -1, 20, 0, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			items := []int{1, 2}
			r := NewResponse(items, Params{tc.page, tc.size}, tc.total)
			if r.Page != tc.page || r.PageSize != tc.size || r.Total != tc.total || r.TotalPages != tc.pages || r.HasNext != tc.next || r.HasPrev != tc.prev || !reflect.DeepEqual(r.Items, items) {
				t.Fatalf("unexpected response: %+v", r)
			}
		})
	}
}

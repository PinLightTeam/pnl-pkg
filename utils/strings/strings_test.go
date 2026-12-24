package strings

import "testing"

func TestSliceString(t *testing.T) {
	for _, tc := range []struct {
		src   string
		limit int
		want  string
	}{
		{"", 0, ""}, {"hello", 0, ""}, {"hello", 3, "hel"}, {"hello", 5, "hello"}, {"hello", 10, "hello"}, {"Привет🌍", 7, "Привет🌍"}, {"Привет🌍", 3, "При"}, {"🌍🎉", 1, "🌍"},
	} {
		if got := SliceString(tc.src, tc.limit); got != tc.want {
			t.Errorf("SliceString(%q,%d)=%q, want %q", tc.src, tc.limit, got, tc.want)
		}
	}
}

func TestExtractEmailDomain(t *testing.T) {
	for _, tc := range []struct {
		email, want string
		bad         bool
	}{
		{"user@example.com", "example.com", false}, {"a@sub.example.com", "sub.example.com", false}, {"", "", true}, {"example.com", "", true}, {"a@b@c", "", true},
	} {
		t.Run(tc.email, func(t *testing.T) {
			got, err := ExtractEmailDomain(tc.email)
			if (err != nil) != tc.bad || got != tc.want {
				t.Fatalf("got %q, %v; want %q, error=%v", got, err, tc.want, tc.bad)
			}
		})
	}
}

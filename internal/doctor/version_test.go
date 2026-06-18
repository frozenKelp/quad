package doctor

import "testing"

func TestVersionGE(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"5.4.2", "5.0", true},
		{"5.0", "5.0", true},
		{"4.9", "5.0", false},
		{"5.10", "5.4", true},
		{"5.4.2-rc1", "5.4", true},
		{"5", "5.0.0", true},
		{"abc", "5.0", false}, // malformed component -> 0
		{"", "5.0", false},    // empty -> 0
	}
	for _, c := range cases {
		if got := versionGE(c.a, c.b); got != c.want {
			t.Errorf("versionGE(%q,%q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

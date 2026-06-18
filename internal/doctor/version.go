package doctor

import "strings"

// versionGE reports whether dotted numeric version a >= b, compared
// component-by-component numerically (so 5.10 >= 5.4). A trailing non-numeric
// suffix on a component (e.g. "2-rc1") is truncated at the first non-digit.
func versionGE(a, b string) bool {
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(as) || i < len(bs); i++ {
		var x, y int
		if i < len(as) {
			x = leadingInt(as[i])
		}
		if i < len(bs) {
			y = leadingInt(bs[i])
		}
		if x != y {
			return x > y
		}
	}
	return true
}

func leadingInt(s string) int {
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			break
		}
		n = n*10 + int(r-'0')
	}
	return n
}

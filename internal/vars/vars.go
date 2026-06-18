// Package vars resolves ${VAR} references in QUAD manifests and unit files.
// $$ is an escape for a literal $ (so $${X} stays ${X}, unexpanded).
package vars

import (
	"fmt"
	"strings"
)

// Substitute expands ${VAR} references in s, looking each name up via lookup.
// $$ produces a literal $; a $ not followed by $ or { is left as a literal $.
// An unterminated ${ or a lookup error is returned.
func Substitute(s string, lookup func(name string) (string, error)) (string, error) {
	var b strings.Builder
	for i := 0; i < len(s); {
		if s[i] == '$' && i+1 < len(s) {
			switch s[i+1] {
			case '$':
				b.WriteByte('$')
				i += 2
				continue
			case '{':
				end := strings.IndexByte(s[i+2:], '}')
				if end < 0 {
					return "", fmt.Errorf("unterminated ${ in %q", s)
				}
				name := s[i+2 : i+2+end]
				if name == "" {
					return "", fmt.Errorf("empty ${} in %q", s)
				}
				val, err := lookup(name)
				if err != nil {
					return "", err
				}
				b.WriteString(val)
				i += 2 + end + 1
				continue
			}
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String(), nil
}

// Resolve fully expands every value in a vars map, following ${VAR} references
// transitively. Undefined references and cycles return an error.
func Resolve(in map[string]string) (map[string]string, error) {
	out := make(map[string]string, len(in))
	inProgress := make(map[string]bool)

	var resolve func(name string) (string, error)
	resolve = func(name string) (string, error) {
		if v, done := out[name]; done {
			return v, nil
		}
		if inProgress[name] {
			return "", fmt.Errorf("variable cycle through %q", name)
		}
		raw, ok := in[name]
		if !ok {
			return "", fmt.Errorf("undefined variable %q", name)
		}
		inProgress[name] = true
		v, err := Substitute(raw, resolve)
		delete(inProgress, name)
		if err != nil {
			return "", err
		}
		out[name] = v
		return v, nil
	}

	for name := range in {
		if _, err := resolve(name); err != nil {
			return nil, err
		}
	}
	return out, nil
}

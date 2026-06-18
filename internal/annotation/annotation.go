// Package annotation parses QUAD's in-file annotations from the leading comment
// header of a Quadlet unit file:
//
//	#>  <path>   deploy a copy to <path>
//	#~> <path>   deploy a symlink to <path>
//	#$  K = V    set a file-tier variable
//	#<token> ... user-defined annotation (if token is in the registry)
//
// Parsing stops at the first non-comment, non-blank line. Ordinary comments
// are ignored.
package annotation

import (
	"fmt"
	"strings"
)

// Def is a user-defined annotation: a token bound to a config path. Flag means
// the token's presence sets the path to true; otherwise the rest of the line is
// the value.
type Def struct {
	Sets string
	Flag bool
}

// FileTier is the file-tier config extracted from a unit's header.
type FileTier struct {
	Dest string            // deploy destination ("" => not deployed)
	Mode string            // "copy" or "symlink" (set when Dest is set)
	Vars map[string]string // file-tier variables
	Sets map[string]any    // settings set by user annotations (dotted-path keys)
}

// Parse extracts built-in annotations (#>, #~>, #$) and any registered user
// annotations from the leading header of content. A nil registry parses
// built-ins only.
func Parse(content string, registry map[string]Def) (FileTier, error) {
	ft := FileTier{Vars: map[string]string{}, Sets: map[string]any{}}
	for _, raw := range strings.Split(content, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if !strings.HasPrefix(line, "#") {
			break // first real directive — header ends
		}
		body := strings.TrimSpace(line[1:])
		switch {
		case strings.HasPrefix(body, "~>"):
			// ~> must be checked before > to avoid a bare > matching first
			ft.Dest = strings.TrimSpace(body[2:])
			ft.Mode = "symlink"
		case strings.HasPrefix(body, ">"):
			ft.Dest = strings.TrimSpace(body[1:])
			ft.Mode = "copy"
		case strings.HasPrefix(body, "$"):
			k, v, ok := splitKV(body[1:])
			if !ok {
				return FileTier{}, fmt.Errorf("malformed #$ annotation: %q", line)
			}
			ft.Vars[k] = v
		default:
			token, rest := splitToken(body)
			if def, ok := registry[token]; ok {
				if def.Flag {
					ft.Sets[def.Sets] = true
				} else {
					ft.Sets[def.Sets] = strings.TrimSpace(rest)
				}
			}
			// otherwise an ordinary comment — ignore
		}
	}
	return ft, nil
}

// Strip removes QUAD annotation lines (built-in #>, #~>, #$ and any registered
// user annotations) from content's leading comment header, leaving ordinary
// comments and the body intact. A nil registry strips built-ins only.
func Strip(content string, registry map[string]Def) string {
	lines := strings.Split(content, "\n")
	out := make([]string, 0, len(lines))
	inHeader := true
	for _, raw := range lines {
		if inHeader {
			line := strings.TrimSpace(raw)
			if line == "" {
				out = append(out, raw)
				continue
			}
			if strings.HasPrefix(line, "#") {
				body := strings.TrimSpace(line[1:])
				if strings.HasPrefix(body, "~>") || strings.HasPrefix(body, ">") || strings.HasPrefix(body, "$") {
					continue // built-in annotation — drop
				}
				token, _ := splitToken(body)
				if _, ok := registry[token]; ok {
					continue // registered user annotation — drop
				}
				out = append(out, raw) // ordinary comment — keep
				continue
			}
			inHeader = false
		}
		out = append(out, raw)
	}
	return strings.Join(out, "\n")
}

// splitKV splits "key = value" into key and value. Returns ok=false if no '='
// is present or the key is empty after trimming.
func splitKV(s string) (key, val string, ok bool) {
	i := strings.IndexByte(s, '=')
	if i < 0 {
		return "", "", false
	}
	key = strings.TrimSpace(s[:i])
	val = strings.TrimSpace(s[i+1:])
	return key, val, key != ""
}

// splitToken splits a comment body into its first whitespace-delimited token and
// the remainder.
func splitToken(s string) (token, rest string) {
	i := strings.IndexAny(s, " \t")
	if i < 0 {
		return s, ""
	}
	return s[:i], s[i+1:]
}

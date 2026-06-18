package cascade

// Flatten turns a nested settings map (as decoded from TOML [settings] with
// dotted keys, e.g. {"git":{"warn_dirty":true}}) into a flat map keyed by dotted
// path ({"git.warn_dirty": true}), so settings can be merged and looked up
// uniformly across tiers.
func Flatten(m map[string]any) map[string]any {
	out := map[string]any{}
	flattenInto("", m, out)
	return out
}

func flattenInto(prefix string, m map[string]any, out map[string]any) {
	for k, v := range m {
		key := k
		if prefix != "" {
			key = prefix + "." + k
		}
		if sub, ok := v.(map[string]any); ok {
			flattenInto(key, sub, out)
		} else {
			out[key] = v
		}
	}
}

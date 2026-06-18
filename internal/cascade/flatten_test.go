package cascade

import "testing"

func TestFlatten(t *testing.T) {
	in := map[string]any{
		"git": map[string]any{"warn_dirty": true},
		"x":   "y",
	}
	out := Flatten(in)
	if out["git.warn_dirty"] != true {
		t.Errorf("git.warn_dirty = %v, want true", out["git.warn_dirty"])
	}
	if out["x"] != "y" {
		t.Errorf("x = %v, want y", out["x"])
	}
	if len(out) != 2 {
		t.Errorf("flattened map has %d keys, want 2: %#v", len(out), out)
	}
}

func TestFlattenNil(t *testing.T) {
	if got := Flatten(nil); len(got) != 0 {
		t.Errorf("Flatten(nil) = %#v, want empty", got)
	}
}

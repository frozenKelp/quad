package vars

import "testing"

func TestSubstituteEscape(t *testing.T) {
	got, err := Substitute("$${VAR} literal", func(string) (string, error) {
		t.Fatal("lookup must not be called for an escaped $$")
		return "", nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if got != "${VAR} literal" {
		t.Errorf("got %q, want %q", got, "${VAR} literal")
	}
}

func TestResolveTransitive(t *testing.T) {
	out, err := Resolve(map[string]string{
		"REGISTRY": "docker.io",
		"IMAGE":    "${REGISTRY}/nginx:1.27",
	})
	if err != nil {
		t.Fatal(err)
	}
	if out["IMAGE"] != "docker.io/nginx:1.27" {
		t.Errorf("IMAGE = %q, want docker.io/nginx:1.27", out["IMAGE"])
	}
}

func TestResolveUndefined(t *testing.T) {
	if _, err := Resolve(map[string]string{"A": "${MISSING}"}); err == nil {
		t.Fatal("expected error for undefined variable")
	}
}

func TestResolveCycle(t *testing.T) {
	if _, err := Resolve(map[string]string{"A": "${B}", "B": "${A}"}); err == nil {
		t.Fatal("expected error for variable cycle")
	}
}

func TestResolveSelfReference(t *testing.T) {
	if _, err := Resolve(map[string]string{"A": "${A}"}); err == nil {
		t.Fatal("expected error for direct self-reference")
	}
}

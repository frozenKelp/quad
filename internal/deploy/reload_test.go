package deploy

import "testing"

func TestReloadBothContexts(t *testing.T) {
	rec := &recExecer{}
	if err := Reload(true, true, rec); err != nil {
		t.Fatal(err)
	}
	if len(rec.calls) != 2 {
		t.Fatalf("calls = %v, want 2 (system + user)", rec.calls)
	}
	if rec.calls[0][0] != "sudo" {
		t.Errorf("first call not sudo: %v", rec.calls[0])
	}
}

func TestReloadNone(t *testing.T) {
	rec := &recExecer{}
	if err := Reload(false, false, rec); err != nil {
		t.Fatal(err)
	}
	if len(rec.calls) != 0 {
		t.Errorf("expected no reload, got %v", rec.calls)
	}
}

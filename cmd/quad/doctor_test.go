package main

import (
	"strings"
	"testing"
)

func TestDoctorCommandRegistered(t *testing.T) {
	for _, c := range newRootCmd().Commands() {
		if c.Name() == "doctor" {
			return
		}
	}
	t.Fatal("doctor command not registered")
}

func TestDoctorRunsAndIsInformational(t *testing.T) {
	cmd := newRootCmd()
	var out strings.Builder
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"doctor"})
	// doctor is read-only and informational: it must NOT error even when checks
	// fail on this host.
	if err := cmd.Execute(); err != nil {
		t.Fatalf("doctor returned error: %v", err)
	}
	if out.Len() == 0 {
		t.Error("doctor produced no output")
	}
	if !strings.Contains(out.String(), "doctor") {
		t.Errorf("expected a doctor header/summary, got:\n%s", out.String())
	}
}

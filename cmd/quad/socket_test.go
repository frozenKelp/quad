package main

import (
	"strings"
	"testing"
)

func TestSocketCommandRegistered(t *testing.T) {
	for _, c := range newRootCmd().Commands() {
		if c.Name() == "socket" {
			return
		}
	}
	t.Fatal("socket command not registered")
}

func TestSocketUnknownAction(t *testing.T) {
	cmd := newRootCmd()
	cmd.SetArgs([]string{"socket", "frobnicate"})
	cmd.SetOut(&strings.Builder{})
	cmd.SetErr(&strings.Builder{})
	if err := cmd.Execute(); err == nil {
		t.Fatal("expected an error for an unknown socket action")
	}
}

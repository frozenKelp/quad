package main

import (
	"strings"
	"testing"
)

func TestDeployCommandRegistered(t *testing.T) {
	root := newRootCmd()
	var found bool
	for _, c := range root.Commands() {
		if c.Name() == "deploy" {
			found = true
		}
	}
	if !found {
		t.Fatal("deploy command not registered")
	}
}

func TestDeployHelpMentionsReload(t *testing.T) {
	cmd := newRootCmd()
	var out strings.Builder
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"deploy", "--help"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "reload") {
		t.Errorf("deploy help should mention reload:\n%s", out.String())
	}
}

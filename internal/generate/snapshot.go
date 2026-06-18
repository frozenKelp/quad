package generate

import (
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// Commit stages all of gen and commits a timestamped snapshot to its git repo.
// It is a no-op (returns false) when nothing changed. The gen dir must already
// be a git repo (created by `quad init`).
func Commit(gen string) (bool, error) {
	if out, err := exec.Command("git", "-C", gen, "add", "-A").CombinedOutput(); err != nil {
		return false, fmt.Errorf("git add: %v: %s", err, out)
	}
	status, err := exec.Command("git", "-C", gen, "status", "--porcelain").Output()
	if err != nil {
		return false, fmt.Errorf("git status: %w", err)
	}
	if strings.TrimSpace(string(status)) == "" {
		return false, nil
	}
	msg := time.Now().UTC().Format(time.RFC3339)
	if out, err := exec.Command("git", "-C", gen, "commit", "-m", msg).CombinedOutput(); err != nil {
		return false, fmt.Errorf("git commit: %v: %s", err, out)
	}
	return true, nil
}

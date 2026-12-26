package core

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// DetectRepoAdapter inspects repoRoot to configure base branch, worktree layout,
// verification commands, and optional Helms ecosystem adapters automatically.
func DetectRepoAdapter(repoRoot string) RepoAdapter {
	absRoot, err := filepath.Abs(repoRoot)
	if err != nil {
		absRoot = repoRoot
	}
	repoName := filepath.Base(absRoot)
	homeDir, _ := os.UserHomeDir()
	worktreeRoot := filepath.Join(homeDir, ".worktrees", repoName)

	adapter := RepoAdapter{
		RepoName:         repoName,
		BaseBranch:       detectBaseBranch(absRoot),
		WorktreeRoot:     worktreeRoot,
		WorktreeProvider: "git",
		VerifyCommands:   []string{},
	}

	if fileExists(filepath.Join(absRoot, ".agents", "plugins", "workshop-dev")) {
		adapter.HasWorkshopDev = true
		adapter.WorktreeProvider = "workshop-dev"
		adapter.PostMergeCommand = "make live-develop"
	}

	if fileExists(filepath.Join(absRoot, ".rules", "config.json")) {
		adapter.HasRulebook = true
		adapter.RuleFilesToUpdate = []string{".rules/"}
	}

	if hasNorthstarRef(absRoot) {
		adapter.HasNorthstar = true
	}

	// Detect default verification commands based on repo build systems.
	if fileExists(filepath.Join(absRoot, "Makefile")) && adapter.HasWorkshopDev {
		adapter.VerifyCommands = append(adapter.VerifyCommands, "make check < /dev/null")
	} else {
		if fileExists(filepath.Join(absRoot, "go.mod")) {
			adapter.VerifyCommands = append(adapter.VerifyCommands, "go test -race ./...")
		}
		if fileExists(filepath.Join(absRoot, "package.json")) {
			adapter.VerifyCommands = append(adapter.VerifyCommands, "npm test")
		}
		if fileExists(filepath.Join(absRoot, "Cargo.toml")) {
			adapter.VerifyCommands = append(adapter.VerifyCommands, "cargo test")
		}
		if fileExists(filepath.Join(absRoot, "Package.swift")) {
			adapter.VerifyCommands = append(adapter.VerifyCommands, "swift test")
		}
	}

	return adapter
}

func detectBaseBranch(repoRoot string) string {
	// Check if origin/develop exists first (Workshop convention), then origin/HEAD, then current branch.
	if gitRefExists(repoRoot, "refs/remotes/origin/develop") || gitRefExists(repoRoot, "refs/heads/develop") {
		return "develop"
	}
	cmd := exec.Command("git", "-C", repoRoot, "symbolic-ref", "--short", "refs/remotes/origin/HEAD")
	if out, err := cmd.Output(); err == nil {
		ref := strings.TrimSpace(string(out))
		ref = strings.TrimPrefix(ref, "origin/")
		if ref != "" {
			return ref
		}
	}
	return "main"
}

func gitRefExists(repoRoot, ref string) bool {
	cmd := exec.Command("git", "-C", repoRoot, "show-ref", "--verify", "--quiet", ref)
	return cmd.Run() == nil
}

func hasNorthstarRef(repoRoot string) bool {
	return gitRefExists(repoRoot, "refs/heads/northstar-roadmap") ||
		gitRefExists(repoRoot, "refs/remotes/origin/northstar-roadmap")
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

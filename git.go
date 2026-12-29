package main

import (
	"bytes"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/log"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
)

// getStagedDiff returns the diff of staged changes.
func getStagedDiff() (string, error) {
	cmd := exec.Command("git", "diff", "--staged")
	var out bytes.Buffer
	cmd.Stdout = &out
	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("failed to get staged diff: %w", err)
	}
	return out.String(), nil
}

// commitChanges commits the changes with the given message and author options.
func commitChanges(message string, opts commitOptions) error {
	// Open the repository
	repo, err := git.PlainOpenWithOptions(".", &git.PlainOpenOptions{DetectDotGit: true})
	if err != nil {
		return fmt.Errorf("failed to open git repository: %w", err)
	}

	// Get the working tree
	w, err := repo.Worktree()
	if err != nil {
		return fmt.Errorf("failed to get worktree: %w", err)
	}

	// Get current time for commit timestamp
	now := time.Now()

	// Commit the changes
	_, err = w.Commit(message, &git.CommitOptions{
		Author: &object.Signature{
			Name:  opts.AuthorName,
			Email: opts.AuthorEmail,
			When:  now,
		},
		Committer: &object.Signature{
			Name:  opts.AuthorName,
			Email: opts.AuthorEmail,
			When:  now,
		},
	})
	if err != nil {
		return fmt.Errorf("failed to commit changes: %w", err)
	}

	log.Info("Changes committed successfully.")
	return nil
}

// getGitConfig retrieves a Git configuration value.
func getGitConfig(key string) (string, error) {
	cmd := exec.Command("git", "config", "--get", key)
	var out bytes.Buffer
	cmd.Stdout = &out
	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("failed to get git config %s: %w", key, err)
	}
	return strings.TrimSpace(out.String()), nil
}

// getGitTopLevelDir returns the top-level directory of the current Git repository.
func getGitTopLevelDir() (string, error) {
	cmd := exec.Command("git", "rev-parse", "--show-toplevel")
	var out bytes.Buffer
	cmd.Stdout = &out
	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("failed to get git top-level directory: %w", err)
	}
	return strings.TrimSpace(out.String()), nil
}

// getGitHooksPath returns the path to the .git/hooks directory.
func getGitHooksPath() (string, error) {
	topLevelDir, err := getGitTopLevelDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(topLevelDir, ".git", "hooks"), nil
}

// isGitRepository checks if the current directory is within a Git repository.
func isGitRepository() bool {
	_, err := getGitTopLevelDir()
	return err == nil
}

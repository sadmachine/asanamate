package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/sadmachine/asanamate/internal/config"
	"github.com/sadmachine/asanamate/internal/drafts"
)

// runDraftCommand runs `asanamate draft`. With --exists it prints nothing and
// exits 0 when a draft is saved for the task, 1 when not.
func runDraftCommand(args []string) int {
	if len(args) > 0 && args[0] == "--exists" {
		if len(args) != 2 {
			fmt.Fprint(os.Stderr, usage)
			return 2
		}
		ok, err := draftExists(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "asanamate:", err)
			return 1
		}
		if ok {
			return 0
		}
		return 1
	}
	if err := runDraft(args, os.Stdin); err != nil {
		fmt.Fprintln(os.Stderr, "asanamate:", err)
		return 1
	}
	return 0
}

// runDraft saves a comment draft for a task, the same draft the comment box
// opens, without posting it. It never replaces an existing draft.
func runDraft(args []string, stdin io.Reader) error {
	if len(args) != 2 {
		return fmt.Errorf("draft: wrong number of arguments\n%s", usage)
	}
	gid, err := taskArg(args[0])
	if err != nil {
		return fmt.Errorf("draft: %w", err)
	}
	text := args[1]
	if text == "-" {
		b, err := io.ReadAll(stdin)
		if err != nil {
			return fmt.Errorf("draft: reading stdin: %w", err)
		}
		text = string(b)
	}
	if strings.TrimSpace(text) == "" {
		return errors.New("draft: empty text")
	}
	stateDir, workspace, err := draftScope()
	if err != nil {
		return err
	}
	store, existing, err := drafts.OpenComment(stateDir, workspace, gid)
	if err != nil {
		return fmt.Errorf("draft: %w", err)
	}
	if existing.Text != "" || len(existing.Files) > 0 || len(existing.Changes) > 0 || existing.Branch != nil {
		return fmt.Errorf("draft: a draft already exists for %s", gid)
	}
	if err := store.Save(drafts.Comment{Text: text}); err != nil {
		return fmt.Errorf("draft: %w", err)
	}
	return nil
}

// draftExists reports whether a comment draft is saved for a task.
func draftExists(arg string) (bool, error) {
	gid, err := taskArg(arg)
	if err != nil {
		return false, fmt.Errorf("draft: %w", err)
	}
	stateDir, workspace, err := draftScope()
	if err != nil {
		return false, err
	}
	return drafts.HasComment(stateDir, workspace, gid), nil
}

func draftScope() (stateDir, workspace string, err error) {
	cfg, err := loadConfig()
	if err != nil {
		return "", "", err
	}
	stateDir, err = config.StateDir()
	return stateDir, cfg.Workspace, err
}

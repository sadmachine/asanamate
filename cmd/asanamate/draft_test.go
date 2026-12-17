package main

import (
	"strings"
	"testing"

	"github.com/sadmachine/asanamate/internal/config"
	"github.com/sadmachine/asanamate/internal/drafts"
)

// draftCLI configures workspace "1" with no Asana token and returns the
// state directory drafts are stored under.
func draftCLI(t *testing.T) string {
	t.Helper()
	cliConfig(t, "workspace = \"1\"\n")
	t.Setenv(config.TokenEnv, "")
	dir, err := config.StateDir()
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func storedDraft(t *testing.T, stateDir, gid string) string {
	t.Helper()
	_, d, err := drafts.OpenComment(stateDir, "1", gid)
	if err != nil {
		t.Fatal(err)
	}
	return d.Text
}

func TestDraftSavesFromStdin(t *testing.T) {
	dir := draftCLI(t)
	if err := runDraft([]string{"42", "-"}, strings.NewReader("hello\n")); err != nil {
		t.Fatal(err)
	}
	if got := storedDraft(t, dir, "42"); got != "hello\n" {
		t.Fatalf("draft = %q", got)
	}
}

func TestDraftSavesArgumentText(t *testing.T) {
	dir := draftCLI(t)
	if err := runDraft([]string{"42", "on dev"}, strings.NewReader("")); err != nil {
		t.Fatal(err)
	}
	if got := storedDraft(t, dir, "42"); got != "on dev" {
		t.Fatalf("draft = %q", got)
	}
}

func TestDraftRefusesExisting(t *testing.T) {
	dir := draftCLI(t)
	if err := runDraft([]string{"42", "first"}, strings.NewReader("")); err != nil {
		t.Fatal(err)
	}
	err := runDraft([]string{"42", "second"}, strings.NewReader(""))
	if err == nil || !strings.Contains(err.Error(), "a draft already exists for 42") {
		t.Fatalf("err = %v", err)
	}
	if got := storedDraft(t, dir, "42"); got != "first" {
		t.Fatalf("draft = %q", got)
	}
}

func TestDraftExists(t *testing.T) {
	draftCLI(t)
	url := "https://app.asana.com/1/9/project/7/task/42"
	for _, arg := range []string{"42", url} {
		ok, err := draftExists(arg)
		if err != nil || ok {
			t.Fatalf("before save %s: %v %v", arg, ok, err)
		}
	}
	if err := runDraft([]string{url, "text"}, strings.NewReader("")); err != nil {
		t.Fatal(err)
	}
	for _, arg := range []string{"42", url} {
		ok, err := draftExists(arg)
		if err != nil || !ok {
			t.Fatalf("after save %s: %v %v", arg, ok, err)
		}
	}
}

func TestDraftRejectsEmpty(t *testing.T) {
	draftCLI(t)
	if err := runDraft([]string{"42", "-"}, strings.NewReader("  \n")); err == nil {
		t.Fatal("want error for empty draft")
	}
	if ok, _ := draftExists("42"); ok {
		t.Fatal("empty draft saved")
	}
}

func TestDraftExitCodes(t *testing.T) {
	draftCLI(t)
	if code := run([]string{"draft", "--exists", "42"}); code != 1 {
		t.Fatalf("missing draft exit = %d", code)
	}
	if code := run([]string{"draft", "42", "text"}); code != 0 {
		t.Fatalf("save exit = %d", code)
	}
	if code := run([]string{"draft", "--exists", "42"}); code != 0 {
		t.Fatalf("existing draft exit = %d", code)
	}
}

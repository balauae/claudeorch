package mux

import (
	"os/exec"
	"testing"
)

// 'mux stop work' must not touch a session whose name merely starts with
// "work": a bare tmux "-t co-work" is a prefix match.
func TestKillSession_DoesNotHitPrefixMatchingSession(t *testing.T) {
	if _, err := exec.LookPath("tmux"); err != nil {
		t.Skip("tmux not installed")
	}
	t.Setenv("TMUX_TMPDIR", t.TempDir()) // private tmux server
	t.Setenv("TMUX", "")

	if err := CreateSession("work", "p", "w", "sleep 30"); err != nil {
		t.Fatal(err)
	}
	if err := CreateSession("workspace", "p", "w", "sleep 30"); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = exec.Command("tmux", "kill-server").Run()
	}()

	if err := KillSession("work"); err != nil {
		t.Fatalf("KillSession: %v", err)
	}
	if SessionExists("work") {
		t.Error("session work should be gone")
	}
	if !SessionExists("workspace") {
		t.Error("KillSession(work) also killed workspace (prefix match)")
	}
}

// A name that only prefix-matches an existing session must not "exist".
func TestSessionExists_IsExact(t *testing.T) {
	if _, err := exec.LookPath("tmux"); err != nil {
		t.Skip("tmux not installed")
	}
	t.Setenv("TMUX_TMPDIR", t.TempDir())
	t.Setenv("TMUX", "")
	if err := CreateSession("workspace", "p", "w", "sleep 30"); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = exec.Command("tmux", "kill-server").Run() }()

	if SessionExists("work") {
		t.Error("SessionExists(work) matched workspace")
	}
	if err := AddWindow("workspace", "w2", "sleep 30"); err != nil {
		t.Errorf("AddWindow on the exact session failed: %v", err)
	}
	if n, err := WindowCount("workspace"); err != nil || n != 2 {
		t.Errorf("WindowCount = %d, %v; want 2", n, err)
	}
}

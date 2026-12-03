package ipc

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/killedjun/focus-timer/internal/store"
)

func TestOneLineRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path, save := filepath.Join(dir, "agent.port"), filepath.Join(dir, "saves.json")
	if err := store.Save(save, store.Saves{Total: 7}); err != nil {
		t.Fatal(err)
	}
	s, err := Listen(path, save)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- s.Serve() }()
	defer func() {
		s.Close()
		if err := <-done; err != nil {
			t.Error(err)
		}
	}()
	for _, step := range []struct {
		action  string
		running bool
	}{{"status", false}, {"resume", true}, {"pause", false}} {
		response, err := Call(path, step.action)
		if err != nil || response.Total != 7 || response.PID != os.Getpid() || response.Running != step.running {
			t.Fatalf("%s: %+v %v", step.action, response, err)
		}
	}
	if _, err := Call(path, "unknown"); err == nil {
		t.Fatal("unsupported request accepted")
	}
}

func TestPortWriteFailure(t *testing.T) {
	dir := t.TempDir()
	if s, err := Listen(dir, filepath.Join(dir, "saves.json")); err == nil {
		s.Close()
		t.Fatal("writing port over directory should fail")
	}
}

func TestMissingPort(t *testing.T) {
	if _, err := Call(filepath.Join(t.TempDir(), "missing.port"), "status"); err == nil {
		t.Fatal("missing port accepted")
	}
}

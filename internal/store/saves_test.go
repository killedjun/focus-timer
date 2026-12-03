package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestCompleteAndReload(t *testing.T) {
	path := filepath.Join(t.TempDir(), "FocusTimer", "saves.json")
	if err := Save(path, Saves{Total: 7}); err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	s, err := Complete(path, at)
	if err != nil || s.Total != 8 || len(s.Sessions) != 1 {
		t.Fatalf("complete: %+v %v", s, err)
	}
	if _, err := uuid.Parse(s.Sessions[0].ID); err != nil {
		t.Fatal(err)
	}
	s, err = Load(path)
	if err != nil || s.Total != 8 || !s.Sessions[0].CompletedAt.Equal(at) {
		t.Fatalf("reload: %+v %v", s, err)
	}
	if !strings.Contains(s.Report(at), "今日完成：1") {
		t.Fatal(s.Report(at))
	}
	if err := Save(path, s); err != nil {
		t.Fatalf("cannot replace existing saves: %v", err)
	}
}

func TestCorruptSaveIsNotOverwritten(t *testing.T) {
	path := filepath.Join(t.TempDir(), "saves.json")
	before := []byte("{bad json")
	if err := os.WriteFile(path, before, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Complete(path, time.Now()); err == nil {
		t.Fatal("accepted corrupt file")
	}
	after, _ := os.ReadFile(path)
	if string(after) != string(before) {
		t.Fatal("corrupt file overwritten")
	}
}

func TestLegacyTotalAndMissingSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "saves.json")
	if s, err := Load(path); err != nil || s.Total != 0 {
		t.Fatal(s, err)
	}
	if err := os.WriteFile(path, []byte(`{"total":7}`), 0600); err != nil {
		t.Fatal(err)
	}
	if s, err := Load(path); err != nil || s.Total != 7 {
		t.Fatal(s, err)
	}
}

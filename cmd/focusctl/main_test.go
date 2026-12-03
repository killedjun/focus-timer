package main

import (
	"bytes"
	"encoding/csv"
	"path/filepath"
	"testing"

	"github.com/killedjun/focus-timer/internal/store"
)

func TestHelpAndExport(t *testing.T) {
	var stdout, stderr bytes.Buffer
	t.Setenv("APPDATA", t.TempDir())
	if code := run([]string{"--help"}, &stdout, &stderr); code != 0 {
		t.Fatal(code, stderr.String())
	}
	if code := run([]string{"--export", filepath.Join(t.TempDir(), "export.csv")}, &stdout, &stderr); code != 0 {
		t.Fatal(code, stderr.String())
	}
}

func TestLegacyCSV(t *testing.T) {
	var b bytes.Buffer
	if err := exportCSV(&b, store.Saves{Total: 7}); err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(&b).ReadAll()
	if err != nil || len(rows) != 2 || rows[1][3] != "7" {
		t.Fatal(rows, err)
	}
}

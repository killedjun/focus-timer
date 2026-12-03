package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
)

type Session struct {
	ID          string    `json:"id"`
	CompletedAt time.Time `json:"completed_at"`
	Minutes     int       `json:"minutes"`
}

type Saves struct {
	Total    int       `json:"total"`
	Sessions []Session `json:"sessions,omitempty"`
}

func Path() (string, error) {
	root := os.Getenv("APPDATA")
	if root == "" {
		return "", errors.New("APPDATA is not set")
	}
	return filepath.Join(root, "FocusTimer", "saves.json"), nil
}

func Load(path string) (Saves, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Saves{}, nil
	}
	if err != nil {
		return Saves{}, err
	}
	var s Saves
	if err := json.Unmarshal(b, &s); err != nil {
		return Saves{}, fmt.Errorf("invalid saves.json (not overwritten): %w", err)
	}
	if s.Total < 0 || s.Total < len(s.Sessions) {
		return Saves{}, errors.New("invalid total in saves.json")
	}
	return s, nil
}

// Save replaces the file only after the complete JSON has been flushed.
func Save(path string, s Saves) error {
	if s.Total < 0 || s.Total < len(s.Sessions) {
		return errors.New("invalid total")
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), "saves-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(append(b, '\n')); err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}

func Complete(path string, at time.Time) (Saves, error) {
	s, err := Load(path)
	if err != nil {
		return Saves{}, err
	}
	id, err := uuid.NewRandom()
	if err != nil {
		return Saves{}, err
	}
	s.Total++
	s.Sessions = append(s.Sessions, Session{ID: id.String(), CompletedAt: at, Minutes: 25})
	if err := Save(path, s); err != nil {
		return Saves{}, err
	}
	return s, nil
}

func (s Saves) Report(now time.Time) string {
	today := 0
	minutes := 0
	for _, session := range s.Sessions {
		minutes += session.Minutes
		if session.CompletedAt.In(now.Location()).Format("2006-01-02") == now.Format("2006-01-02") {
			today++
		}
	}
	return fmt.Sprintf("累计番茄：%d\n今日完成：%d\n已记录会话：%d\n已记录专注：%d 分钟", s.Total, today, len(s.Sessions), minutes)
}

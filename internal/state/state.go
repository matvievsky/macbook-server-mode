// Package state persists the desired server-mode state as JSON.
package state

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// DirName is the directory name under ~/.config.
const DirName = "macbook-server-mode"

// State is the persisted server-mode intent.
// DeadlineUnix is a Unix timestamp; 0 means unlimited.
// UpdatedAt is marshalled as RFC3339 by encoding/json.
type State struct {
	Desired      string    `json:"desired"`
	DeadlineUnix int64     `json:"deadline_unix"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// New validates desired and builds a State stamped with now.
func New(desired string, deadlineUnix int64, now time.Time) (*State, error) {
	if desired != "on" && desired != "off" {
		return nil, fmt.Errorf("invalid desired state %q: must be \"on\" or \"off\"", desired)
	}
	if deadlineUnix < 0 {
		return nil, fmt.Errorf("invalid deadline_unix %d: must be >= 0", deadlineUnix)
	}
	return &State{Desired: desired, DeadlineUnix: deadlineUnix, UpdatedAt: now}, nil
}

// IsExpired reports whether the deadline has been reached. A deadline of 0
// (unlimited) never expires.
func (s *State) IsExpired(now time.Time) bool {
	return s.DeadlineUnix > 0 && !now.Before(time.Unix(s.DeadlineUnix, 0))
}

// Remaining returns the time left until the deadline, or 0 when unlimited
// or already expired.
func (s *State) Remaining(now time.Time) time.Duration {
	if s.DeadlineUnix <= 0 {
		return 0
	}
	d := time.Unix(s.DeadlineUnix, 0).Sub(now)
	if d < 0 {
		return 0
	}
	return d
}

// DefaultPath returns ~/.config/macbook-server-mode/state.json.
func DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", DirName, "state.json"), nil
}

// Load reads and validates the state file at path.
func Load(path string) (*State, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var s State
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("parse state file %s: %w", path, err)
	}
	if s.Desired != "on" && s.Desired != "off" {
		return nil, fmt.Errorf("state file %s: invalid desired %q", path, s.Desired)
	}
	return &s, nil
}

// Save writes s to path atomically (temp file + rename), creating the
// parent directory as needed.
func Save(path string, s *State) error {
	if s.Desired != "on" && s.Desired != "off" {
		return fmt.Errorf("invalid desired state %q: must be \"on\" or \"off\"", s.Desired)
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmp, err := os.CreateTemp(dir, ".state-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmpName, 0o644); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}

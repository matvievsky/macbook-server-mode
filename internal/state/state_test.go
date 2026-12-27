package state

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSaveLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "state.json")
	now := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	s, err := New("on", now.Add(8*time.Hour).Unix(), now)
	if err != nil {
		t.Fatal(err)
	}
	if err := Save(path, s); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("saved file is not JSON: %v", err)
	}
	if decoded["desired"] != "on" {
		t.Errorf("desired = %v, want on", decoded["desired"])
	}
	if decoded["updated_at"] != "2026-12-27T12:00:00Z" {
		t.Errorf("updated_at = %v, want RFC3339", decoded["updated_at"])
	}
	loaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Desired != "on" || loaded.DeadlineUnix != s.DeadlineUnix {
		t.Errorf("loaded = %+v, want desired on deadline %d", loaded, s.DeadlineUnix)
	}
	if !loaded.UpdatedAt.Equal(now) {
		t.Errorf("loaded UpdatedAt = %v, want %v", loaded.UpdatedAt, now)
	}
}

func TestLoadMissing(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "nope.json")); err == nil {
		t.Fatal("Load(missing) returned nil error")
	}
}

func TestNewInvalid(t *testing.T) {
	if _, err := New("maybe", 0, time.Now()); err == nil {
		t.Fatal("New with invalid desired returned nil error")
	}
}

func TestDeadlineLogic(t *testing.T) {
	now := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	unlimited, _ := New("on", 0, now)
	if unlimited.IsExpired(now.Add(100 * 24 * time.Hour)) {
		t.Error("unlimited state reported expired")
	}
	if unlimited.Remaining(now) != 0 {
		t.Error("unlimited Remaining != 0")
	}
	timed, _ := New("on", now.Add(time.Hour).Unix(), now)
	if timed.IsExpired(now) || timed.IsExpired(now.Add(59*time.Minute)) {
		t.Error("timed state expired too early")
	}
	if !timed.IsExpired(now.Add(time.Hour)) {
		t.Error("timed state not expired at deadline")
	}
	if got := timed.Remaining(now); got != time.Hour {
		t.Errorf("Remaining = %v, want 1h", got)
	}
}

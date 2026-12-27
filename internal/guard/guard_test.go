package guard

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/matvievsky/macbook-server-mode/internal/state"
)

type fakeRunner struct {
	calls []string
}

func (f *fakeRunner) Run(name string, args ...string) ([]byte, error) {
	f.calls = append(f.calls, strings.Join(append([]string{name}, args...), " "))
	return nil, nil
}

func save(t *testing.T, path string, s *state.State) {
	t.Helper()
	if err := state.Save(path, s); err != nil {
		t.Fatal(err)
	}
}

func TestTickOnNotExpiredAppliesOn(t *testing.T) {
	now := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	path := filepath.Join(t.TempDir(), "state.json")
	s, _ := state.New("on", now.Add(time.Hour).Unix(), now)
	save(t, path, s)
	r := &fakeRunner{}
	if err := New(r, path).Tick(now); err != nil {
		t.Fatal(err)
	}
	if len(r.calls) != 4 {
		t.Errorf("calls = %v, want 4 on-profile calls", r.calls)
	}
	if !strings.Contains(r.calls[0], "disablesleep 1") {
		t.Errorf("first call = %q, want disablesleep 1", r.calls[0])
	}
}

func TestTickExpiredOnSwitchesOff(t *testing.T) {
	now := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	path := filepath.Join(t.TempDir(), "state.json")
	s, _ := state.New("on", now.Add(-time.Minute).Unix(), now)
	save(t, path, s)
	r := &fakeRunner{}
	if err := New(r, path).Tick(now); err != nil {
		t.Fatal(err)
	}
	loaded, err := state.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Desired != "off" || loaded.DeadlineUnix != 0 {
		t.Errorf("loaded = %+v, want off/unlimited after expiry", loaded)
	}
	if len(r.calls) != 3 || !strings.Contains(r.calls[0], "disablesleep 0") {
		t.Errorf("calls = %v, want 3 off-profile calls starting with disablesleep 0", r.calls)
	}
}

func TestTickOffAppliesOff(t *testing.T) {
	now := time.Now()
	path := filepath.Join(t.TempDir(), "state.json")
	s, _ := state.New("off", 0, now)
	save(t, path, s)
	r := &fakeRunner{}
	if err := New(r, path).Tick(now); err != nil {
		t.Fatal(err)
	}
	if len(r.calls) != 3 {
		t.Errorf("calls = %v, want 3 off-profile calls", r.calls)
	}
}

func TestTickMissingStateIsNoop(t *testing.T) {
	r := &fakeRunner{}
	if err := New(r, filepath.Join(t.TempDir(), "missing.json")).Tick(time.Now()); err != nil {
		t.Fatal(err)
	}
	if len(r.calls) != 0 {
		t.Errorf("calls = %v, want none for missing state", r.calls)
	}
}

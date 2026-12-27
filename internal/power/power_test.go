package power

import (
	"fmt"
	"strings"
	"testing"
)

type fakeRunner struct {
	calls   []string
	failKey string
}

func (f *fakeRunner) Run(name string, args ...string) ([]byte, error) {
	f.calls = append(f.calls, strings.Join(append([]string{name}, args...), " "))
	for _, arg := range args {
		if arg == f.failKey {
			return nil, fmt.Errorf("pmset failed for %s", arg)
		}
	}
	return nil, nil
}

func TestApplyOnProfile(t *testing.T) {
	r := &fakeRunner{}
	if err := Apply(r, OnProfile); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"sudo -n pmset -a disablesleep 1",
		"sudo -n pmset -a autorestart 1",
		"sudo -n pmset -a powernap 0",
		"sudo -n pmset -a tcpkeepalive 0",
	}
	if strings.Join(r.calls, "\n") != strings.Join(want, "\n") {
		t.Errorf("calls = %v, want %v", r.calls, want)
	}
}

func TestApplyOffProfileLeavesAutorestart(t *testing.T) {
	r := &fakeRunner{}
	if err := Apply(r, OffProfile); err != nil {
		t.Fatal(err)
	}
	for _, call := range r.calls {
		if strings.Contains(call, "autorestart") {
			t.Errorf("off profile touched autorestart: %v", r.calls)
		}
	}
	if len(r.calls) != 3 {
		t.Errorf("off calls = %v, want 3 settings", r.calls)
	}
}

func TestApplyCollectsErrors(t *testing.T) {
	r := &fakeRunner{failKey: "powernap"}
	err := Apply(r, OnProfile)
	if err == nil {
		t.Fatal("Apply returned nil error despite powernap failure")
	}
	if len(r.calls) != len(OnProfile.Settings) {
		t.Errorf("calls = %v, want all settings attempted", r.calls)
	}
}

func TestProfileFor(t *testing.T) {
	if _, err := ProfileFor("on"); err != nil {
		t.Fatal(err)
	}
	if _, err := ProfileFor("off"); err != nil {
		t.Fatal(err)
	}
	if _, err := ProfileFor("standby"); err == nil {
		t.Fatal("ProfileFor accepted invalid state")
	}
}

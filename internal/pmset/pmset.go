// Package pmset wraps the macOS pmset tool behind a Runner interface so
// callers and tests never depend on exec directly.
package pmset

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// Runner executes a command and returns its combined output.
type Runner interface {
	Run(name string, args ...string) ([]byte, error)
}

// ExecRunner runs commands with os/exec.
type ExecRunner struct{}

// NewExecRunner returns a Runner backed by os/exec.
func NewExecRunner() Runner { return ExecRunner{} }

// Run implements Runner.
func (ExecRunner) Run(name string, args ...string) ([]byte, error) {
	out, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg != "" {
			return out, fmt.Errorf("%s %s: %w: %s", name, strings.Join(args, " "), err, msg)
		}
		return out, fmt.Errorf("%s %s: %w", name, strings.Join(args, " "), err)
	}
	return out, nil
}

// Status holds the power settings parsed from `pmset -g`.
// A field is only meaningful when its key is present in Present.
type Status struct {
	SleepDisabled int
	Powernap      int
	TCPKeepAlive  int
	Sleep         int
	DisplaySleep  int
	Present       map[string]bool
}

// ParseStatus parses `pmset -g` output. Lines look like
// "powernap             0" or "sleep                0 (sleep prevented by ...)".
// The first token is the key and the second is an integer; trailing
// annotations are ignored. If a key appears more than once, the last
// occurrence wins. Non-integer lines are skipped.
func ParseStatus(data []byte) Status {
	s := Status{Present: map[string]bool{}}
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		value, err := strconv.Atoi(fields[1])
		if err != nil {
			continue
		}
		switch fields[0] {
		case "SleepDisabled":
			s.SleepDisabled = value
			s.Present["SleepDisabled"] = true
		case "powernap":
			s.Powernap = value
			s.Present["powernap"] = true
		case "tcpkeepalive":
			s.TCPKeepAlive = value
			s.Present["tcpkeepalive"] = true
		case "sleep":
			s.Sleep = value
			s.Present["sleep"] = true
		case "displaysleep":
			s.DisplaySleep = value
			s.Present["displaysleep"] = true
		}
	}
	return s
}

// Query runs `pmset -g` through r and parses the result.
func Query(r Runner) (Status, error) {
	out, err := r.Run("pmset", "-g")
	if err != nil {
		return Status{}, err
	}
	return ParseStatus(out), nil
}

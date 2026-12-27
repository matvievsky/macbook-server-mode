// Package power defines the pmset profiles for server mode on and off
// and applies them through a pmset.Runner.
package power

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/matvievsky/macbook-server-mode/internal/pmset"
)

// Setting is one pmset key/value pair.
type Setting struct {
	Key   string
	Value int
}

// Profile is an ordered list of pmset settings.
type Profile struct {
	Name     string
	Settings []Setting
}

// OnProfile keeps the machine awake: no sleep, auto-restart after power
// failure, and the maintenance/sleep services that can still sleep the
// machine despite disablesleep disabled.
var OnProfile = Profile{
	Name: "on",
	Settings: []Setting{
		{Key: "disablesleep", Value: 1},
		{Key: "autorestart", Value: 1},
		{Key: "powernap", Value: 0},
		{Key: "tcpkeepalive", Value: 0},
	},
}

// OffProfile restores normal behaviour. autorestart is intentionally left
// untouched when turning off.
var OffProfile = Profile{
	Name: "off",
	Settings: []Setting{
		{Key: "disablesleep", Value: 0},
		{Key: "powernap", Value: 1},
		{Key: "tcpkeepalive", Value: 1},
	},
}

// ProfileFor returns the profile for a desired state ("on" or "off").
func ProfileFor(desired string) (Profile, error) {
	switch desired {
	case "on":
		return OnProfile, nil
	case "off":
		return OffProfile, nil
	default:
		return Profile{}, fmt.Errorf("unknown desired state %q: must be \"on\" or \"off\"", desired)
	}
}

// Apply sets every setting in p via `sudo -n pmset -a <key> <value>`.
// All settings are attempted even if one fails; failures are joined into
// a single error so the caller can fail loudly with a non-zero exit.
func Apply(r pmset.Runner, p Profile) error {
	var errs []error
	for _, s := range p.Settings {
		if _, err := r.Run("sudo", "-n", "pmset", "-a", s.Key, strconv.Itoa(s.Value)); err != nil {
			errs = append(errs, fmt.Errorf("pmset -a %s %d: %w", s.Key, s.Value, err))
		}
	}
	return errors.Join(errs...)
}

// Package guard enforces the persisted desired state on a tick.
// It exists because pmset settings such as SleepDisabled can reset after
// wake; the guard re-applies the profile every minute and switches an
// expired timed "on" back to "off".
package guard

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"time"

	"github.com/matvievsky/macbook-server-mode/internal/pmset"
	"github.com/matvievsky/macbook-server-mode/internal/power"
	"github.com/matvievsky/macbook-server-mode/internal/state"
)

// Guard enforces state at StatePath using Runner. Now is injectable for
// tests and defaults to time.Now.
type Guard struct {
	Runner    pmset.Runner
	StatePath string
	Now       func() time.Time
}

// New returns a Guard using time.Now.
func New(r pmset.Runner, statePath string) *Guard {
	return &Guard{Runner: r, StatePath: statePath, Now: time.Now}
}

// Tick enforces the state once at time now. If the state is "on" and its
// deadline has passed, the state is rewritten as "off" (unlimited) and
// the off profile is applied. A missing state file is a no-op.
func (g *Guard) Tick(now time.Time) error {
	s, err := state.Load(g.StatePath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) || os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if s.Desired == "on" && s.IsExpired(now) {
		s.Desired = "off"
		s.DeadlineUnix = 0
		s.UpdatedAt = now
		if err := state.Save(g.StatePath, s); err != nil {
			return err
		}
		return power.Apply(g.Runner, power.OffProfile)
	}
	profile, err := power.ProfileFor(s.Desired)
	if err != nil {
		return err
	}
	return power.Apply(g.Runner, profile)
}

// Run ticks immediately, then every interval until ctx is cancelled.
// A non-positive interval defaults to 60 seconds. The first tick error
// stops the loop and is returned.
func (g *Guard) Run(ctx context.Context, interval time.Duration) error {
	if interval <= 0 {
		interval = 60 * time.Second
	}
	if err := g.Tick(g.Now()); err != nil {
		return err
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			if err := g.Tick(g.Now()); err != nil {
				return err
			}
		}
	}
}

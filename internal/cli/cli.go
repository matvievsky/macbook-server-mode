// Package cli implements the servermode command line. Run returns a
// process exit code and writes to the provided streams, which keeps
// main.go a thin entry point.
package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"github.com/matvievsky/macbook-server-mode/internal/guard"
	"github.com/matvievsky/macbook-server-mode/internal/launchd"
	"github.com/matvievsky/macbook-server-mode/internal/notify"
	"github.com/matvievsky/macbook-server-mode/internal/pmset"
	"github.com/matvievsky/macbook-server-mode/internal/power"
	"github.com/matvievsky/macbook-server-mode/internal/state"
)

// Version is printed by `servermode version`.
const Version = "0.1.0"

const helpText = `servermode - macOS server mode: keep the Mac awake

Usage:
  servermode on [hours]   Enable server mode (default 8 hours, 0 = unlimited)
  servermode off          Disable server mode
  servermode status       Show pmset power settings and saved state
  servermode guard        Run the foreground daemon that enforces saved state
  servermode install      Install sudoers entry and LaunchAgent guard
  servermode uninstall    Remove LaunchAgent guard and sudoers entry
  servermode help         Show this help
  servermode version      Print the version

On profile:  disablesleep 1, autorestart 1, powernap 0, tcpkeepalive 0
Off profile: disablesleep 0, powernap 1, tcpkeepalive 1
`

// Run dispatches args (without the program name) and returns an exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stdout, helpText)
		return 0
	}
	switch args[0] {
	case "on":
		return cmdOn(args[1:], stdout, stderr)
	case "off":
		return cmdOff(stdout, stderr)
	case "status":
		return cmdStatus(stdout, stderr)
	case "guard":
		return cmdGuard(stderr)
	case "install":
		return cmdInstall(stdout, stderr)
	case "uninstall":
		return cmdUninstall(stdout, stderr)
	case "help", "-h", "--help":
		fmt.Fprint(stdout, helpText)
		return 0
	case "version", "-v", "--version":
		fmt.Fprintf(stdout, "servermode %s\n", Version)
		return 0
	default:
		fmt.Fprintf(stderr, "servermode: unknown command %q\n\n%s", args[0], helpText)
		return 2
	}
}

func cmdOn(args []string, stdout, stderr io.Writer) int {
	hours, err := parseHours(args)
	if err != nil {
		fmt.Fprintf(stderr, "servermode: %v\n", err)
		return 2
	}
	now := time.Now()
	var deadline int64
	if hours > 0 {
		deadline = now.Add(time.Duration(hours) * time.Hour).Unix()
	}
	s, err := state.New("on", deadline, now)
	if err != nil {
		fmt.Fprintf(stderr, "servermode: %v\n", err)
		return 1
	}
	if err := saveState(s, stderr); err != nil {
		return 1
	}
	if err := power.Apply(pmset.NewExecRunner(), power.OnProfile); err != nil {
		fmt.Fprintf(stderr, "servermode: apply on profile: %v\n", err)
		return 1
	}
	if hours == 0 {
		notify.Notify("Server mode", "Server mode on (unlimited)")
		fmt.Fprintln(stdout, "servermode: on (unlimited)")
	} else {
		notify.Notify("Server mode", fmt.Sprintf("Server mode on for %d hour(s)", hours))
		fmt.Fprintf(stdout, "servermode: on for %d hour(s)\n", hours)
	}
	return 0
}

func cmdOff(stdout, stderr io.Writer) int {
	s, err := state.New("off", 0, time.Now())
	if err != nil {
		fmt.Fprintf(stderr, "servermode: %v\n", err)
		return 1
	}
	if err := saveState(s, stderr); err != nil {
		return 1
	}
	if err := power.Apply(pmset.NewExecRunner(), power.OffProfile); err != nil {
		fmt.Fprintf(stderr, "servermode: apply off profile: %v\n", err)
		return 1
	}
	notify.Notify("Server mode", "Server mode off")
	fmt.Fprintln(stdout, "servermode: off")
	return 0
}

func saveState(s *state.State, stderr io.Writer) error {
	path, err := state.DefaultPath()
	if err != nil {
		fmt.Fprintf(stderr, "servermode: state path: %v\n", err)
		return err
	}
	if err := state.Save(path, s); err != nil {
		fmt.Fprintf(stderr, "servermode: save state: %v\n", err)
		return err
	}
	return nil
}

func parseHours(args []string) (int, error) {
	if len(args) == 0 {
		return 8, nil
	}
	if len(args) > 1 {
		return 0, fmt.Errorf("on takes at most one argument: hours")
	}
	hours, err := strconv.Atoi(args[0])
	if err != nil {
		return 0, fmt.Errorf("invalid hours %q: must be an integer", args[0])
	}
	if hours < 0 {
		return 0, fmt.Errorf("invalid hours %d: must be >= 0", hours)
	}
	return hours, nil
}

func cmdStatus(stdout, stderr io.Writer) int {
	st, err := pmset.Query(pmset.NewExecRunner())
	if err != nil {
		fmt.Fprintf(stderr, "servermode: pmset -g: %v\n", err)
		return 1
	}
	fmt.Fprintln(stdout, "pmset -g:")
	printSetting(stdout, "SleepDisabled", st.Present["SleepDisabled"], st.SleepDisabled)
	printSetting(stdout, "powernap", st.Present["powernap"], st.Powernap)
	printSetting(stdout, "tcpkeepalive", st.Present["tcpkeepalive"], st.TCPKeepAlive)
	printSetting(stdout, "sleep", st.Present["sleep"], st.Sleep)
	printSetting(stdout, "displaysleep", st.Present["displaysleep"], st.DisplaySleep)

	path, err := state.DefaultPath()
	if err != nil {
		fmt.Fprintf(stdout, "state: error: %v\n", err)
		return 0
	}
	s, err := state.Load(path)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Fprintln(stdout, "state: no state file")
			return 0
		}
		fmt.Fprintf(stdout, "state: error: %v\n", err)
		return 0
	}
	now := time.Now()
	switch {
	case s.DeadlineUnix == 0:
		fmt.Fprintf(stdout, "state: desired=%s deadline=none (unlimited) updated_at=%s\n", s.Desired, s.UpdatedAt.Format(time.RFC3339))
	case s.IsExpired(now):
		fmt.Fprintf(stdout, "state: desired=%s deadline expired updated_at=%s\n", s.Desired, s.UpdatedAt.Format(time.RFC3339))
	default:
		fmt.Fprintf(stdout, "state: desired=%s deadline in %s updated_at=%s\n", s.Desired, s.Remaining(now).Round(time.Second), s.UpdatedAt.Format(time.RFC3339))
	}
	return 0
}

func printSetting(w io.Writer, name string, present bool, value int) {
	if !present {
		fmt.Fprintf(w, "  %s: unknown\n", name)
		return
	}
	fmt.Fprintf(w, "  %s: %d\n", name, value)
}

func cmdGuard(stderr io.Writer) int {
	path, err := state.DefaultPath()
	if err != nil {
		fmt.Fprintf(stderr, "servermode: state path: %v\n", err)
		return 1
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := guard.New(pmset.NewExecRunner(), path).Run(ctx, 60*time.Second); err != nil {
		fmt.Fprintf(stderr, "servermode: guard: %v\n", err)
		return 1
	}
	return 0
}

func cmdInstall(stdout, stderr io.Writer) int {
	exe, err := os.Executable()
	if err != nil {
		fmt.Fprintf(stderr, "servermode: executable path: %v\n", err)
		return 1
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	if err := launchd.Install(exe, pmset.NewExecRunner()); err != nil {
		fmt.Fprintf(stderr, "servermode: install: %v\n", err)
		return 1
	}
	fmt.Fprintln(stdout, "servermode: installed")
	return 0
}

func cmdUninstall(stdout, stderr io.Writer) int {
	if err := launchd.Uninstall(pmset.NewExecRunner()); err != nil {
		fmt.Fprintf(stderr, "servermode: uninstall: %v\n", err)
		return 1
	}
	fmt.Fprintln(stdout, "servermode: uninstalled")
	return 0
}

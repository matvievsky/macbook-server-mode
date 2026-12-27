// Package launchd renders and installs the LaunchAgent and sudoers
// entries that let the guard run without a password.
package launchd

import (
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/matvievsky/macbook-server-mode/internal/pmset"
)

// Label is the LaunchAgent label.
const Label = "com.matvievsky.macbook-server-mode-guard"

// SudoersFile is where the passwordless pmset rules live.
const SudoersFile = "/etc/sudoers.d/macbook-server-mode"

var pmsetKeys = []string{"disablesleep", "autorestart", "powernap", "tcpkeepalive"}

// RenderSudoers renders NOPASSWD rules for /usr/bin/pmset -a for every
// key servermode manages.
func RenderSudoers(username string) string {
	var b strings.Builder
	b.WriteString("# Managed by servermode. Do not edit by hand.\n")
	for _, key := range pmsetKeys {
		fmt.Fprintf(&b, "%s ALL=(root) NOPASSWD: /usr/bin/pmset -a %s *\n", username, key)
	}
	return b.String()
}

// RenderPlist renders a LaunchAgent plist running "<binaryPath> guard"
// with RunAtLoad and KeepAlive.
func RenderPlist(binaryPath string) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>` + Label + `</string>
	<key>ProgramArguments</key>
	<array>
		<string>` + xmlEscape(binaryPath) + `</string>
		<string>guard</string>
	</array>
	<key>RunAtLoad</key>
	<true/>
	<key>KeepAlive</key>
	<true/>
	<key>StandardOutPath</key>
	<string>/tmp/` + Label + `.log</string>
	<key>StandardErrorPath</key>
	<string>/tmp/` + Label + `.log</string>
</dict>
</plist>
`)
	return b.String()
}

func xmlEscape(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, "\"", "&quot;")
	return s
}

// PlistPath returns ~/Library/LaunchAgents/<Label>.plist for home.
func PlistPath(home string) string {
	return filepath.Join(home, "Library", "LaunchAgents", Label+".plist")
}

func currentUsername() (string, error) {
	if u, err := user.Current(); err == nil && u.Username != "" {
		return u.Username, nil
	}
	if name := os.Getenv("USER"); name != "" {
		return name, nil
	}
	return "", fmt.Errorf("cannot determine current username")
}

// Install writes the sudoers file (validated with visudo -cf first) and
// the LaunchAgent plist, then bootstraps the agent into gui/<uid>.
// File operations go through sudo so they work from an interactive
// terminal; a password may be prompted for.
func Install(binaryPath string, r pmset.Runner) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	if err := installSudoers(r); err != nil {
		return err
	}
	plistPath := PlistPath(home)
	if err := os.MkdirAll(filepath.Dir(plistPath), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(plistPath, []byte(RenderPlist(binaryPath)), 0o644); err != nil {
		return err
	}
	if _, err := r.Run("launchctl", "bootstrap", "gui/"+strconv.Itoa(os.Getuid()), plistPath); err != nil {
		return fmt.Errorf("launchctl bootstrap: %w", err)
	}
	return nil
}

func installSudoers(r pmset.Runner) error {
	username, err := currentUsername()
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp("", "servermode-sudoers-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.WriteString(RenderSudoers(username)); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if _, err := r.Run("visudo", "-cf", tmpName); err != nil {
		return fmt.Errorf("visudo -cf %s: %w", tmpName, err)
	}
	if _, err := r.Run("sudo", "cp", tmpName, SudoersFile); err != nil {
		return fmt.Errorf("sudo cp sudoers file: %w", err)
	}
	if _, err := r.Run("sudo", "chown", "root:wheel", SudoersFile); err != nil {
		return fmt.Errorf("sudo chown sudoers file: %w", err)
	}
	if _, err := r.Run("sudo", "chmod", "0440", SudoersFile); err != nil {
		return fmt.Errorf("sudo chmod sudoers file: %w", err)
	}
	return nil
}

// Uninstall boots out the agent and removes the plist and sudoers file.
// A missing agent or file is not an error.
func Uninstall(r pmset.Runner) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	// Best effort: the agent may not be loaded.
	_, _ = r.Run("launchctl", "bootout", "gui/"+strconv.Itoa(os.Getuid())+"/"+Label)
	if err := os.Remove(PlistPath(home)); err != nil && !os.IsNotExist(err) {
		return err
	}
	if _, err := r.Run("sudo", "rm", "-f", SudoersFile); err != nil {
		return fmt.Errorf("sudo rm sudoers file: %w", err)
	}
	return nil
}

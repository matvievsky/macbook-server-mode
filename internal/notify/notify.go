// Package notify posts best-effort desktop notifications via osascript.
// Failures are ignored by design: a notification must never fail a command.
package notify

import (
	"os/exec"
	"strings"
)

// Notify shows a macOS notification with the given title and message.
func Notify(title, message string) {
	script := "display notification " + appleScriptQuote(message) + " with title " + appleScriptQuote(title)
	_ = exec.Command("osascript", "-e", script).Run()
}

func appleScriptQuote(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "\"", "\\\"")
	return "\"" + s + "\""
}

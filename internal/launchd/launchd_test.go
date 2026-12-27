package launchd

import (
	"strings"
	"testing"
)

func TestRenderPlist(t *testing.T) {
	plist := RenderPlist("/Users/test/bin/servermode")
	for _, want := range []string{
		Label,
		"<string>/Users/test/bin/servermode</string>",
		"<string>guard</string>",
		"<key>RunAtLoad</key>",
		"<key>KeepAlive</key>",
	} {
		if !strings.Contains(plist, want) {
			t.Errorf("plist missing %q:\n%s", want, plist)
		}
	}
}

func TestRenderSudoers(t *testing.T) {
	content := RenderSudoers("matvievsky")
	for _, key := range []string{"disablesleep", "autorestart", "powernap", "tcpkeepalive"} {
		if !strings.Contains(content, "matvievsky ALL=(root) NOPASSWD: /usr/bin/pmset -a "+key+" *") {
			t.Errorf("sudoers missing NOPASSWD rule for %s:\n%s", key, content)
		}
	}
}

func TestPlistPath(t *testing.T) {
	got := PlistPath("/Users/test")
	want := "/Users/test/Library/LaunchAgents/" + Label + ".plist"
	if got != want {
		t.Errorf("PlistPath = %q, want %q", got, want)
	}
}

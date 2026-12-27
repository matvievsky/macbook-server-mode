package pmset

import (
	"testing"
)

const sample = `System-wide power settings:
 SleepDisabled		1
Currently in use:
 standby              1
 hibernatefile        /var/vm/sleepimage
 powernap             0
 sleep                0 (sleep prevented by coreaudiod, powerd)
 displaysleep         180
 tcpkeepalive         0
 powermode            0
`

func TestParseStatus(t *testing.T) {
	s := ParseStatus([]byte(sample))
	if s.SleepDisabled != 1 || !s.Present["SleepDisabled"] {
		t.Errorf("SleepDisabled = %d present=%v, want 1/true", s.SleepDisabled, s.Present["SleepDisabled"])
	}
	if s.Powernap != 0 || !s.Present["powernap"] {
		t.Errorf("Powernap = %d present=%v, want 0/true", s.Powernap, s.Present["powernap"])
	}
	if s.TCPKeepAlive != 0 || !s.Present["tcpkeepalive"] {
		t.Errorf("TCPKeepAlive = %d present=%v, want 0/true", s.TCPKeepAlive, s.Present["tcpkeepalive"])
	}
	if s.Sleep != 0 || !s.Present["sleep"] {
		t.Errorf("Sleep = %d present=%v, want 0/true", s.Sleep, s.Present["sleep"])
	}
	if s.DisplaySleep != 180 || !s.Present["displaysleep"] {
		t.Errorf("DisplaySleep = %d present=%v, want 180/true", s.DisplaySleep, s.Present["displaysleep"])
	}
}

func TestParseStatusMissingKeys(t *testing.T) {
	s := ParseStatus([]byte(" standby              1\n"))
	if s.Present["powernap"] || s.Present["SleepDisabled"] || s.Present["sleep"] {
		t.Errorf("Present = %v, want no tracked keys", s.Present)
	}
}

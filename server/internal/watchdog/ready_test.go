package watchdog

import (
	"testing"
	"time"
)

func TestReadyStatusRejectsStaleOrWrongProcess(t *testing.T) {
	now := time.Now()
	clear := Status{PID: 42, HostID: "fixture", Mode: "clear", StateValid: true, LastCheck: now}
	if !readyStatus(clear, 42, "fixture", "clear", now) {
		t.Fatal("fresh watchdog for the current process was not ready")
	}
	if readyStatus(clear, 41, "fixture", "clear", now) || readyStatus(clear, 42, "other", "clear", now) ||
		readyStatus(clear, 42, "fixture", "clear", now.Add(StatusStaleAfter+time.Second)) {
		t.Fatal("stale or unrelated status was considered ready")
	}
	contained := clear
	contained.Mode, contained.LockPresent, contained.LockValid, contained.ManualResume = "contained", true, true, true
	if readyStatus(contained, 42, "fixture", "contained", now) {
		t.Fatal("unconfirmed stop was considered ready")
	}
	contained.StopConfirmed = true
	if !readyStatus(contained, 42, "fixture", "contained", now) || readyStatus(contained, 42, "fixture", "clear", now) {
		t.Fatal("confirmed containment was not distinguished from clear")
	}
}

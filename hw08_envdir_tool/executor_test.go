package main

import "testing"

func TestRunCmd(t *testing.T) {
	t.Setenv("OTUS_CHANGED", "before")
	t.Setenv("OTUS_REMOVED", "before")
	t.Setenv("OTUS_EMPTY", "before")
	t.Setenv("OTUS_INHERITED", "original=value")

	env := Environment{
		"OTUS_CHANGED": {Value: "after=value"},
		"OTUS_REMOVED": {NeedRemove: true},
		"OTUS_EMPTY":   {},
		"OTUS_ADDED":   {Value: "new\nvalue"},
	}
	script := `set -eu
test "$OTUS_CHANGED" = "after=value"
test "${OTUS_REMOVED+x}" = ""
test "${OTUS_EMPTY+x}" = x
test "$OTUS_EMPTY" = ""
test "$OTUS_INHERITED" = "original=value"
test "$OTUS_ADDED" = "new
value"
test "$1" = "argument with spaces"
test "$2" = "k=v"
exit 29`
	if code := RunCmd([]string{"/bin/sh", "-c", script, "sh", "argument with spaces", "k=v"}, env); code != 29 {
		t.Fatalf("RunCmd() = %d, want 29", code)
	}
}

func TestRunCmdMissingExecutable(t *testing.T) {
	if code := RunCmd([]string{t.TempDir() + "/missing"}, nil); code == 0 {
		t.Fatal("RunCmd() reported success for a missing executable")
	}
}

func TestRunCmdTerminatedBySignal(t *testing.T) {
	if code := RunCmd([]string{"/bin/sh", "-c", `kill -TERM "$$"`}, nil); code != 143 {
		t.Fatalf("RunCmd() = %d after SIGTERM, want 143", code)
	}
}

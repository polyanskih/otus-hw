package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestReadDir(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"VALUE":        "  first\x00second\x00 \t\nignored",
		"REMOVE":       "",
		"BLANK_FIRST":  "\nignored",
		"SPACES_ONLY":  " \t",
		"NO_LINE_FEED": "value\t",
		"INVALID=NAME": "ignored",
	}
	for name, value := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(value), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "subdir"), 0o700); err != nil {
		t.Fatal(err)
	}

	want := Environment{
		"VALUE":        {Value: "  first\nsecond\n"},
		"REMOVE":       {NeedRemove: true},
		"BLANK_FIRST":  {},
		"SPACES_ONLY":  {},
		"NO_LINE_FEED": {Value: "value"},
	}
	got, err := ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ReadDir() = %#v, want %#v", got, want)
	}
}

func TestReadDirLongLine(t *testing.T) {
	dir := t.TempDir()
	value := strings.Repeat("x", 70*1024)
	if err := os.WriteFile(filepath.Join(dir, "LONG"), []byte(value+"\nignored"), 0o600); err != nil {
		t.Fatal(err)
	}

	env, err := ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := env["LONG"]; got != (EnvValue{Value: value}) {
		t.Fatalf("LONG has length %d and NeedRemove=%t, want length %d and NeedRemove=false",
			len(got.Value), got.NeedRemove, len(value))
	}
}

func TestReadDirMissingDirectory(t *testing.T) {
	if _, err := ReadDir(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("ReadDir() succeeded for a missing directory")
	}
}

package ioinput

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadTextOptionDirectFileAndStdin(t *testing.T) {
	val, ok, err := ReadTextOption(true, "hello", false, "", "note", nil)
	if err != nil || !ok || val != "hello" {
		t.Fatalf("direct read failed: val=%q ok=%v err=%v", val, ok, err)
	}

	fPath := filepath.Join(t.TempDir(), "body.txt")
	want := "line1\nline2 \"quotes\" 🐉"
	if err := os.WriteFile(fPath, []byte(want), 0o644); err != nil {
		t.Fatal(err)
	}
	val, ok, err = ReadTextOption(false, "", true, fPath, "note", nil)
	if err != nil || !ok || val != want {
		t.Fatalf("file read failed: val=%q ok=%v err=%v", val, ok, err)
	}

	val, ok, err = ReadTextOption(false, "", true, "-", "note", strings.NewReader(want))
	if err != nil || !ok || val != want {
		t.Fatalf("stdin read failed: val=%q ok=%v err=%v", val, ok, err)
	}

	if _, _, err := ReadTextOption(true, "a", true, "-", "note", strings.NewReader("b")); err == nil {
		t.Fatal("expected mutual exclusion error")
	}

	// Single-consumption stdin guard across multiple flags.
	sess := NewSession(strings.NewReader("once"))
	if _, ok, err := sess.ReadTextOption(false, "", true, "-", "first"); err != nil || !ok {
		t.Fatalf("first stdin read failed: ok=%v err=%v", ok, err)
	}
	if _, _, err := sess.ReadTextOption(false, "", true, "-", "second"); err == nil {
		t.Fatal("expected second stdin consumption in same command to fail fast")
	}
}

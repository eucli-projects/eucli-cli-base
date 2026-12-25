package datadir

import (
	"os"
	"path/filepath"
	"testing"

	"eucli-cli-base/internal/exitcode"
	"eucli-cli-base/internal/identity"
)

func TestResolvePrecedenceAndFileRejection(t *testing.T) {
	tmp := t.TempDir()
	envDir := filepath.Join(tmp, "env-dir")
	cliDir := filepath.Join(tmp, "cli-dir")
	t.Setenv(identity.DataDirEnvVar, envDir)

	res, err := Resolve(true, cliDir)
	if err != nil || res.Source != SourceFlag || res.Path != cliDir || !res.IsOverride {
		t.Fatalf("expected flag override, got res=%+v err=%v", res, err)
	}

	res, err = Resolve(false, "")
	if err != nil || res.Source != SourceEnv || res.Path != envDir || !res.IsOverride {
		t.Fatalf("expected env override, got res=%+v err=%v", res, err)
	}

	// Explicitly set empty ENV must fail fast with exit 3 (never fall back to portable).
	t.Setenv(identity.DataDirEnvVar, "")
	if _, err := Resolve(false, ""); err == nil || exitcode.FromError(err).ExitCode != exitcode.ConfigInvalid {
		t.Fatalf("expected ConfigInvalid for explicit empty ENV, got %v", err)
	}

	// Unset ENV falls back cleanly to portable exe-anchored default.
	_ = os.Unsetenv(identity.DataDirEnvVar)
	res, err = Resolve(false, "")
	if err != nil || res.Source != SourcePortable || res.IsOverride {
		t.Fatalf("expected portable default when ENV unset, got res=%+v err=%v", res, err)
	}

	// Ancestor is regular file -> must fail fast.
	fileNode := filepath.Join(tmp, "file-node")
	if err := os.WriteFile(fileNode, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Resolve(true, filepath.Join(fileNode, "nested")); err == nil {
		t.Fatal("expected error when ancestor path is a regular file")
	}
}

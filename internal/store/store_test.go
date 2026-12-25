package store

import (
	"os"
	"path/filepath"
	"testing"

	"eucli-cli-base/internal/datadir"
	"eucli-cli-base/internal/exitcode"
	"eucli-cli-base/internal/identity"
)

func TestCorruptConfigFailsFastWithoutFallback(t *testing.T) {
	dir, err := datadir.Resolve(true, filepath.Join(t.TempDir(), "corrupt-data"))
	if err != nil {
		t.Fatal(err)
	}
	if err := dir.EnsureDir(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir.Path, identity.ConfigFileName), []byte(`{"version": 1, "broken":`), 0o644); err != nil {
		t.Fatal(err)
	}
	st := New(dir)
	_, err = st.Load()
	appErr := exitcode.FromError(err)
	if appErr == nil || appErr.ExitCode != exitcode.ConfigInvalid {
		t.Fatalf("expected ConfigInvalid exit %d for corrupt config.json, got %v", exitcode.ConfigInvalid, err)
	}

	// Negative version on disk MUST fail fast as ConfigInvalid without double error prefix.
	if err := os.WriteFile(filepath.Join(dir.Path, identity.ConfigFileName), []byte(`{"version": -3, "logLevel": "info"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = st.Load()
	appErr = exitcode.FromError(err)
	if appErr == nil || appErr.ExitCode != exitcode.ConfigInvalid {
		t.Fatalf("expected ConfigInvalid for negative version, got %v", err)
	}
}

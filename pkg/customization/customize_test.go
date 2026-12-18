package customization

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadAppliesDefaults(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	partialFile := filepath.Join(dir, "customize.yaml")
	if err := os.WriteFile(partialFile, []byte("disableQRSupport: true\n"), 0o600); err != nil {
		t.Fatalf("writing customize file: %s", err)
	}

	for name, filename := range map[string]string{
		"no file given":     "",
		"file not found":    filepath.Join(dir, "does-not-exist.yaml"),
		"file sets nothing": partialFile,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			cust, err := Load(filename)
			if err != nil {
				t.Fatalf("loading customization: %s", err)
			}

			if cust.AppTitle != "OTS - One Time Secrets" {
				t.Errorf("expected default AppTitle, got %q", cust.AppTitle)
			}

			if cust.MaxSecretSize != defaultMaxSecretSize {
				t.Errorf("expected default MaxSecretSize %d, got %d", defaultMaxSecretSize, cust.MaxSecretSize)
			}
		})
	}
}

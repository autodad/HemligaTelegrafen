package db

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOpenExplainsUnwritableFolder(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root får skriva överallt")
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(dir, 0o755)
	_, err := Open(filepath.Join(dir, "x.db"))
	if err == nil || !strings.Contains(err.Error(), "kan inte skriva i datamappen") {
		t.Fatalf("väntade ett begripligt fel, fick %v", err)
	}
}

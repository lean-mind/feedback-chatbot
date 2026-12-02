package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExitCode(t *testing.T) {
	tests := []struct {
		name              string
		attempted, failed int
		want              int
	}{
		{"everything worked", 3, 0, 0},
		{"nothing needed a synthesis", 0, 0, 0},
		{"some courses failed: files are written but the run is not clean", 3, 1, exitPartial},
		{"every course failed: nothing is written", 3, 3, exitFailed},
	}
	for _, tt := range tests {
		if got := exitCode(tt.attempted, tt.failed); got != tt.want {
			t.Errorf("%s: exitCode(%d, %d) = %d, want %d", tt.name, tt.attempted, tt.failed, got, tt.want)
		}
	}
}

func TestRequireDataDirNeverCreatesIt(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "typo")
	err := requireDataDir(missing)
	if err == nil || !strings.Contains(err.Error(), missing) {
		t.Fatalf("err = %v, want a message naming the folder", err)
	}
	if _, statErr := os.Stat(missing); !os.IsNotExist(statErr) {
		t.Fatal("a mistyped -data must not create the folder")
	}

	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if requireDataDir(file) == nil {
		t.Fatal("a file is not a data folder")
	}
	if err := requireDataDir(t.TempDir()); err != nil {
		t.Fatalf("an existing folder is fine: %v", err)
	}
}

func TestRequireFeedbackExplainsAnEmptyFolder(t *testing.T) {
	err := requireFeedback("/ruta/datos", 0, 0)
	if err == nil || !strings.Contains(err.Error(), "/ruta/datos") || !strings.Contains(err.Error(), "-data") {
		t.Fatalf("err = %v, want a hint about the folder and the -data flag", err)
	}
	if requireFeedback("/ruta", 0, 3) != nil || requireFeedback("/ruta", 2, 0) != nil {
		t.Fatal("reports or events alone are enough to build a dashboard")
	}
}

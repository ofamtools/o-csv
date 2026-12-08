package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTutorialSpec(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	specPath := "docs/tutorials/o-csv.json"
	auto, err := newAutomation(effectiveCatalog().Snapshot())
	if err != nil {
		t.Fatalf("newAutomation: %v", err)
	}
	capture, err := auto.Capture(specPath, cwd)
	if err != nil {
		t.Fatalf("Capture: %v", err)
	}
	if capture.Tool() != "o-csv" {
		t.Fatalf("Tool = %q, want o-csv", capture.Tool())
	}
	if capture.Sections() < 5 {
		t.Fatalf("expected at least 5 sections, got %d", capture.Sections())
	}
	for _, want := range []string{"<!DOCTYPE html>", capture.Title(), "sales.csv", "Step 1"} {
		if !strings.Contains(capture.HTML(), want) {
			t.Errorf("HTML missing %q", want)
		}
	}
	for _, want := range []string{"Output o-csv.mp4", "o-csv docs/tutorials/fixtures/sales.csv", "Enter", "Sleep"} {
		if !strings.Contains(capture.Tape(), want) {
			t.Errorf("Tape missing %q", want)
		}
	}
	if !strings.Contains(capture.SRT(), "00:00:00,000 -->") {
		t.Errorf("SRT missing initial cue timing")
	}

	// Verify the CLI subcommand writes the complete bundle cleanly without touching the fixture.
	fixturePath := filepath.Join(cwd, "docs/tutorials/fixtures/sales.csv")
	beforeFixture, err := os.ReadFile(fixturePath)
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	outDir := t.TempDir()
	var stdout, stderr bytes.Buffer
	code := run([]string{"tutorial", "build", "--spec", specPath, "--out", outDir}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("o-csv tutorial build exited %d: stderr=%q stdout=%q", code, stderr.String(), stdout.String())
	}
	for _, name := range []string{"index.html", "o-csv.tape", "o-csv.srt", "tutorial-data.json"} {
		p := filepath.Join(outDir, name)
		info, err := os.Stat(p)
		if err != nil {
			t.Errorf("missing bundle artifact %s: %v", name, err)
			continue
		}
		if info.Size() == 0 {
			t.Errorf("bundle artifact %s is empty", name)
		}
	}

	afterFixture, err := os.ReadFile(fixturePath)
	if err != nil {
		t.Fatalf("re-read fixture: %v", err)
	}
	if !bytes.Equal(beforeFixture, afterFixture) {
		t.Fatalf("tutorial build modified fixture %s on disk", fixturePath)
	}
}

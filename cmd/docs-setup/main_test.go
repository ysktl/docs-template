package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	docstemplate "github.com/ysktl/docs-template"
	"github.com/ysktl/docs-template/internal/setup"
)

func TestRunHelpAndFlags(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"--help"}, &out, &errBuf, func(string, bool) error {
		t.Fatal("TUI should not launch on --help")
		return nil
	})
	if code != 0 {
		t.Fatalf("expected exit 0 on --help, got %d (stderr=%s)", code, errBuf.String())
	}
	if !strings.Contains(errBuf.String(), "docs-setup check") {
		t.Fatalf("expected usage in stderr, got:\n%s", errBuf.String())
	}

	out.Reset()
	errBuf.Reset()
	code = run([]string{"--unknown-flag"}, &out, &errBuf, func(string, bool) error {
		return nil
	})
	if code != 2 {
		t.Fatalf("expected exit 2 on unknown flag, got %d", code)
	}
}

func TestRunInteractiveArgsAndError(t *testing.T) {
	var gotTarget string
	var gotDry bool
	var out, errBuf bytes.Buffer

	code := run([]string{"--target", "/tmp/repo", "--dry-run"}, &out, &errBuf, func(target string, dry bool) error {
		gotTarget = target
		gotDry = dry
		return nil
	})
	if code != 0 || gotTarget != "/tmp/repo" || !gotDry {
		t.Fatalf("unexpected result: code=%d target=%q dry=%v", code, gotTarget, gotDry)
	}

	code = run(nil, &out, &errBuf, func(string, bool) error {
		return errors.New("tty unavailable")
	})
	if code != 1 || !strings.Contains(errBuf.String(), "tty unavailable") {
		t.Fatalf("expected exit 1 with error, got code=%d stderr=%s", code, errBuf.String())
	}
}

func TestRunCheckCLI(t *testing.T) {
	tmp := t.TempDir()

	// Missing docs directory -> exit 1.
	var out, errBuf bytes.Buffer
	code := run([]string{"check", "--target", tmp}, &out, &errBuf, nil)
	if code != 1 {
		t.Fatalf("expected exit 1 for missing docs, got %d", code)
	}

	// Install valid Large docs and verify check exits 0.
	cfg := setup.DefaultConfig(tmp)
	cfg.Scale = setup.ScaleLarge
	cfg.ProjectName = "Test Large"
	cfg.CreateInitialADR = true
	cfg.ADRTitle = "Initial Setup"
	plan, err := setup.BuildPlan(docstemplate.EmbeddedTemplates, cfg, time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("BuildPlan: %v", err)
	}
	if _, err := setup.ExecutePlan(plan, false); err != nil {
		t.Fatalf("ExecutePlan: %v", err)
	}

	out.Reset()
	errBuf.Reset()
	code = run([]string{"check", "--target", tmp}, &out, &errBuf, nil)
	if code != 0 {
		t.Fatalf("expected exit 0 for valid Large docs, got %d\nout:\n%s\nerr:\n%s", code, out.String(), errBuf.String())
	}
	if !strings.Contains(out.String(), "推定スケール: LARGE") {
		t.Fatalf("expected LARGE in output, got:\n%s", out.String())
	}

	// Remove a required file -> check exits 1.
	if err := os.Remove(filepath.Join(tmp, "docs", "security.md")); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	code = run([]string{"check", "--target", tmp}, &out, &errBuf, nil)
	if code != 1 || !strings.Contains(out.String(), "security.md") {
		t.Fatalf("expected exit 1 mentioning security.md, got code=%d out=%s", code, out.String())
	}
}

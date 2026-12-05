package tui_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	docstemplate "github.com/ysktl/docs-template"
	"github.com/ysktl/docs-template/internal/tui"
)

func sendKey(m tea.Model, key string) tea.Model {
	var msg tea.KeyMsg
	switch key {
	case "enter":
		msg = tea.KeyMsg{Type: tea.KeyEnter}
	case "tab":
		msg = tea.KeyMsg{Type: tea.KeyTab}
	case "esc":
		msg = tea.KeyMsg{Type: tea.KeyEsc}
	case "up":
		msg = tea.KeyMsg{Type: tea.KeyUp}
	case "down":
		msg = tea.KeyMsg{Type: tea.KeyDown}
	case "left":
		msg = tea.KeyMsg{Type: tea.KeyLeft}
	case "right":
		msg = tea.KeyMsg{Type: tea.KeyRight}
	case " ":
		msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{' '}}
	default:
		msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)}
	}
	next, _ := m.Update(msg)
	return next
}

func typeText(m tea.Model, text string) tea.Model {
	for _, r := range text {
		next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = next
	}
	return m
}

func TestWizardSequentialFlow_EndToEnd(t *testing.T) {
	tmp := t.TempDir()

	var m tea.Model = tui.NewModel(docstemplate.EmbeddedTemplates, tmp, false)
	if !strings.Contains(m.View(), "Step 1:") {
		t.Fatalf("expected Step 1 view, got:\n%s", m.View())
	}

	// Step 1 -> Step 2 (target dir is valid temp dir)
	m = sendKey(m, "enter")
	if !strings.Contains(m.View(), "Step 2:") {
		t.Fatalf("expected Step 2 view, got:\n%s", m.View())
	}

	// Toggle question 1 (multi-module -> Middle)
	m = sendKey(m, " ")
	if !strings.Contains(m.View(), "Middle 推奨") {
		t.Fatalf("expected Middle recommendation after toggling Q1, got:\n%s", m.View())
	}

	// Advance to Step 3
	m = sendKey(m, "n")
	if !strings.Contains(m.View(), "Step 3:") {
		t.Fatalf("expected Step 3 view, got:\n%s", m.View())
	}

	// Type project overview after tabbing to summary input
	m = sendKey(m, "tab")
	m = typeText(m, "Order processing service")
	m = sendKey(m, "enter")
	if !strings.Contains(m.View(), "Step 4:") {
		t.Fatalf("expected Step 4 view, got:\n%s", m.View())
	}

	// Enable initial ADR on focus 0
	m = sendKey(m, " ")
	if !strings.Contains(m.View(), "ADR_0001_initial-architecture.md") {
		t.Fatalf("expected ADR preview in Step 4, got:\n%s", m.View())
	}

	// Advance to Step 5 (Review)
	m = sendKey(m, "n")
	if !strings.Contains(m.View(), "Step 5:") {
		t.Fatalf("expected Step 5 view, got:\n%s", m.View())
	}
	if !strings.Contains(m.View(), "Scale: MIDDLE") {
		t.Fatalf("expected MIDDLE scale in Step 5 review, got:\n%s", m.View())
	}

	// Toggle Dry-Run ON then OFF to verify toggle works, then execute!
	m = sendKey(m, "d")
	if !strings.Contains(m.View(), "Dry-Run: ON") {
		t.Fatalf("expected Dry-Run ON")
	}
	m = sendKey(m, "d")
	if !strings.Contains(m.View(), "Dry-Run: OFF") {
		t.Fatalf("expected Dry-Run OFF")
	}

	m = sendKey(m, "enter")
	if !strings.Contains(m.View(), "Step 6: セットアップ完了") {
		t.Fatalf("expected Step 6 completion view, got:\n%s", m.View())
	}

	// Verify expected files were created on disk.
	for _, rel := range []string{
		"docs/README.md",
		"docs/domain-model.md",
		"docs/contracts.md",
		"docs/CLAUDE.md",
		"docs/adr/ADR_0001_initial-architecture.md",
	} {
		if _, err := os.Stat(filepath.Join(tmp, filepath.FromSlash(rel))); err != nil {
			t.Fatalf("expected %s to exist: %v", rel, err)
		}
	}
}

func TestWizardPreventsProceedingOnMissingTarget(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "does-not-exist")
	var m tea.Model = tui.NewModel(docstemplate.EmbeddedTemplates, missing, false)
	m = sendKey(m, "enter")
	if !strings.Contains(m.View(), "Step 1:") {
		t.Fatalf("should stay on Step 1 when target directory does not exist")
	}
}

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
		"docs/AGENTS.md",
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

func TestWizardBackNavigationDryRunAndCheckView(t *testing.T) {
	tmp := t.TempDir()

	// Pre-populate existing docs so Step 1 offers Check view.
	_ = os.MkdirAll(filepath.Join(tmp, "docs"), 0o755)
	_ = os.WriteFile(filepath.Join(tmp, "docs", "README.md"), []byte("- Scale: Small\n"), 0o644)

	var m tea.Model = tui.NewModel(docstemplate.EmbeddedTemplates, tmp, true)

	// Move focus to "既存 docs/ を診断" button (targetFocus: 0 -> 1 -> 2 -> 3) and open Check view.
	m = sendKey(m, "tab")
	m = sendKey(m, "tab")
	m = sendKey(m, "tab")
	m = sendKey(m, "enter")
	if !strings.Contains(m.View(), "既存ドキュメント診断") {
		t.Fatalf("expected Check view, got:\n%s", m.View())
	}

	// Return to Step 1 and advance to Step 2.
	m = sendKey(m, "esc")
	m = sendKey(m, "enter")
	if !strings.Contains(m.View(), "Step 2:") {
		t.Fatalf("expected Step 2, got:\n%s", m.View())
	}

	// Choose Large directly via key '3', then advance to Step 3 -> Step 4.
	m = sendKey(m, "3")
	if !strings.Contains(m.View(), "Large 構成に含まれる文書") {
		t.Fatalf("expected Large preview after pressing '3', got:\n%s", m.View())
	}
	m = sendKey(m, "n")
	m = sendKey(m, "tab")
	m = sendKey(m, "enter")
	if !strings.Contains(m.View(), "Step 4:") {
		t.Fatalf("expected Step 4, got:\n%s", m.View())
	}

	// Verify Tab skips ADR text inputs while ADR is disabled: 0 -> 4 (CLAUDE.md) -> 5 (AGENTS.md) -> 6 (Conflict) -> 7 (Next)
	m = sendKey(m, "tab") // focus 4: CLAUDE.md
	m = sendKey(m, " ")   // cycle to root CLAUDE.md
	if !strings.Contains(m.View(), "リポジトリ直下 CLAUDE.md") {
		t.Fatalf("expected root CLAUDE.md selection, got:\n%s", m.View())
	}
	m = sendKey(m, "tab") // focus 5: AGENTS.md
	m = sendKey(m, " ")   // cycle to root AGENTS.md
	if !strings.Contains(m.View(), "リポジトリ直下 AGENTS.md") {
		t.Fatalf("expected root AGENTS.md selection, got:\n%s", m.View())
	}
	m = sendKey(m, "tab") // focus 6: Conflict
	m = sendKey(m, " ")   // cycle to .bak backup
	if !strings.Contains(m.View(), ".bak.<時刻>") {
		t.Fatalf("expected backup conflict policy, got:\n%s", m.View())
	}

	// Go to Step 5 (Dry-Run ON from constructor), navigate back to Step 4 with Esc, then return to Step 5.
	m = sendKey(m, "n")
	if !strings.Contains(m.View(), "Step 5:") || !strings.Contains(m.View(), "Dry-Run: ON") {
		t.Fatalf("expected Step 5 with Dry-Run ON, got:\n%s", m.View())
	}
	m = sendKey(m, "esc")
	if !strings.Contains(m.View(), "Step 4:") {
		t.Fatalf("expected Esc to return to Step 4, got:\n%s", m.View())
	}
	m = sendKey(m, "n")
	m = sendKey(m, "down")
	m = sendKey(m, "up")

	// Execute in Dry-Run mode -> Step 6 shows Dry-Run completion and leaves existing README untouched.
	m = sendKey(m, "y")
	if !strings.Contains(m.View(), "Dry-Run 完了") {
		t.Fatalf("expected Dry-Run completion view, got:\n%s", m.View())
	}
	readmeBytes, _ := os.ReadFile(filepath.Join(tmp, "docs", "README.md"))
	if string(readmeBytes) != "- Scale: Small\n" {
		t.Fatalf("Dry-Run should not modify existing docs/README.md")
	}

	// Ctrl+C returns tea.Quit command.
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if cmd == nil {
		t.Fatalf("expected non-nil quit command on Ctrl+C")
	}
}

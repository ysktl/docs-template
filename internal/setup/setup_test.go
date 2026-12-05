package setup_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	docstemplate "github.com/ysktl/docs-template"
	"github.com/ysktl/docs-template/internal/setup"
)

var fixedTime = time.Date(2026, 12, 5, 16, 40, 0, 0, time.UTC)

func TestRecommendScale(t *testing.T) {
	cases := []struct {
		name     string
		in       setup.ScaleAssessment
		expected setup.Scale
	}{
		{"default small", setup.ScaleAssessment{}, setup.ScaleSmall},
		{"multi module -> middle", setup.ScaleAssessment{MultiModuleOrMaintainer: true}, setup.ScaleMiddle},
		{"external -> middle", setup.ScaleAssessment{ExternalOrPersistence: true}, setup.ScaleMiddle},
		{"multi team -> large", setup.ScaleAssessment{MultiModuleOrMaintainer: true, MultiEnvOrTeam: true}, setup.ScaleLarge},
		{"security -> large", setup.ScaleAssessment{HighAvailabilitySecurity: true}, setup.ScaleLarge},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, reason := setup.RecommendScale(tc.in)
			if got != tc.expected {
				t.Fatalf("got %s, want %s", got, tc.expected)
			}
			if strings.TrimSpace(reason) == "" {
				t.Fatalf("expected non-empty reason")
			}
		})
	}
}

func TestBuildAndExecutePlan_SmallWithInitialADRAndClaudeInDocs(t *testing.T) {
	tmp := t.TempDir()

	cfg := setup.DefaultConfig(tmp)
	cfg.Scale = setup.ScaleSmall
	cfg.ProjectName = "Billing API"
	cfg.ProjectSummary = "請求処理を一元管理するマイクロサービス。"
	cfg.CreateInitialADR = true
	cfg.ADRTitle = "Use Go and SQLite"
	cfg.ADRSlug = "go sqlite"
	cfg.ADRStatus = "Accepted"
	cfg.ClaudePlacement = setup.ClaudeInDocs

	plan, err := setup.BuildPlan(docstemplate.EmbeddedTemplates, cfg, fixedTime)
	if err != nil {
		t.Fatalf("BuildPlan failed: %v", err)
	}
	if plan.Counts.Create == 0 {
		t.Fatalf("expected files to be created")
	}

	// Dry-run must not write anything.
	dryRes, err := setup.ExecutePlan(plan, true)
	if err != nil {
		t.Fatalf("ExecutePlan dry-run failed: %v", err)
	}
	if dryRes.Failed != 0 || dryRes.Succeeded != plan.Counts.Create {
		t.Fatalf("unexpected dry-run result: %+v", dryRes)
	}
	if _, err := os.Stat(filepath.Join(tmp, "docs")); !os.IsNotExist(err) {
		t.Fatalf("dry-run should not create docs directory")
	}

	// Real execution.
	res, err := setup.ExecutePlan(plan, false)
	if err != nil {
		t.Fatalf("ExecutePlan failed: %v", err)
	}
	if res.Failed != 0 {
		t.Fatalf("expected 0 failures, got %d", res.Failed)
	}

	readme, err := os.ReadFile(filepath.Join(tmp, "docs", "README.md"))
	if err != nil {
		t.Fatalf("read docs/README.md: %v", err)
	}
	if !strings.Contains(string(readme), "# Billing API Documentation") || !strings.Contains(string(readme), "- Scale: Small") {
		t.Fatalf("unexpected docs/README.md content:\n%s", string(readme))
	}

	req, err := os.ReadFile(filepath.Join(tmp, "docs", "requirements.md"))
	if err != nil {
		t.Fatalf("read docs/requirements.md: %v", err)
	}
	if !strings.Contains(string(req), "請求処理を一元管理するマイクロサービス。") {
		t.Fatalf("expected project summary in requirements.md:\n%s", string(req))
	}

	adrPath := filepath.Join(tmp, "docs", "adr", "ADR_0001_go-sqlite.md")
	adrBytes, err := os.ReadFile(adrPath)
	if err != nil {
		t.Fatalf("read initial ADR: %v", err)
	}
	if !strings.Contains(string(adrBytes), "# ADR 0001: Use Go and SQLite") || !strings.Contains(string(adrBytes), "status: Accepted") {
		t.Fatalf("unexpected ADR content:\n%s", string(adrBytes))
	}

	idxBytes, err := os.ReadFile(filepath.Join(tmp, "docs", "adr", "ADR_INDEX.md"))
	if err != nil {
		t.Fatalf("read ADR_INDEX.md: %v", err)
	}
	if !strings.Contains(string(idxBytes), "[ADR-0001](ADR_0001_go-sqlite.md)") {
		t.Fatalf("ADR_INDEX.md missing ADR-0001 link:\n%s", string(idxBytes))
	}

	claudeBytes, err := os.ReadFile(filepath.Join(tmp, "docs", "CLAUDE.md"))
	if err != nil {
		t.Fatalf("read docs/CLAUDE.md: %v", err)
	}
	claudeStr := string(claudeBytes)
	if strings.Contains(claudeStr, "<scale-dir>") {
		t.Fatalf("CLAUDE.md should resolve <scale-dir> placeholder")
	}
	if strings.Contains(claudeStr, "security.md") {
		t.Fatalf("Small CLAUDE.md should not list Large-only security.md")
	}

	report, err := setup.CheckDocs(tmp, "docs")
	if err != nil {
		t.Fatalf("CheckDocs failed: %v", err)
	}
	if !report.Exists || report.DetectedScale != setup.ScaleSmall {
		t.Fatalf("unexpected CheckDocs scale/exists: %+v", report)
	}
	if len(report.MissingRequiredFiles) != 0 || len(report.IndexIssues) != 0 {
		t.Fatalf("expected clean CheckDocs report, got %+v", report)
	}
}

func TestConflictPoliciesAndRootClaudeAppend(t *testing.T) {
	tmp := t.TempDir()
	existingDocs := filepath.Join(tmp, "docs")
	if err := os.MkdirAll(existingDocs, 0o755); err != nil {
		t.Fatal(err)
	}
	existingReq := filepath.Join(existingDocs, "requirements.md")
	if err := os.WriteFile(existingReq, []byte("CUSTOM REQUIREMENTS"), 0o644); err != nil {
		t.Fatal(err)
	}
	rootClaude := filepath.Join(tmp, "CLAUDE.md")
	if err := os.WriteFile(rootClaude, []byte("# Existing Repo Rules\nKeep tests green.\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// 1) Skip policy preserves requirements.md and safely appends to root CLAUDE.md.
	cfg := setup.DefaultConfig(tmp)
	cfg.Scale = setup.ScaleMiddle
	cfg.ClaudePlacement = setup.ClaudeInRoot
	cfg.ConflictPolicy = setup.ConflictSkip

	plan, err := setup.BuildPlan(docstemplate.EmbeddedTemplates, cfg, fixedTime)
	if err != nil {
		t.Fatalf("BuildPlan failed: %v", err)
	}
	if plan.Counts.Skip != 1 || plan.Counts.Append != 1 {
		t.Fatalf("expected Skip=1 and Append=1, got %+v", plan.Counts)
	}

	if _, err := setup.ExecutePlan(plan, false); err != nil {
		t.Fatalf("ExecutePlan failed: %v", err)
	}

	gotReq, _ := os.ReadFile(existingReq)
	if string(gotReq) != "CUSTOM REQUIREMENTS" {
		t.Fatalf("skip policy overwrote existing requirements.md")
	}

	gotClaude, _ := os.ReadFile(rootClaude)
	if !strings.Contains(string(gotClaude), "# Existing Repo Rules") || !strings.Contains(string(gotClaude), "<!-- docs-template:start -->") {
		t.Fatalf("root CLAUDE.md merge failed:\n%s", string(gotClaude))
	}

	// Re-running append updates in place without duplicating the managed block.
	plan2, err := setup.BuildPlan(docstemplate.EmbeddedTemplates, cfg, fixedTime)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := setup.ExecutePlan(plan2, false); err != nil {
		t.Fatal(err)
	}
	gotClaude2, _ := os.ReadFile(rootClaude)
	if strings.Count(string(gotClaude2), "<!-- docs-template:start -->") != 1 {
		t.Fatalf("managed block duplicated on second run:\n%s", string(gotClaude2))
	}

	// 2) Backup policy creates .bak file before overwriting.
	cfg.ConflictPolicy = setup.ConflictBackup
	planBackup, err := setup.BuildPlan(docstemplate.EmbeddedTemplates, cfg, fixedTime)
	if err != nil {
		t.Fatal(err)
	}
	resBackup, err := setup.ExecutePlan(planBackup, false)
	if err != nil {
		t.Fatal(err)
	}
	if resBackup.Failed != 0 {
		t.Fatalf("unexpected failure: %+v", resBackup)
	}
	bakPath := existingReq + ".bak." + fixedTime.Format("20060102-150405")
	bakBytes, err := os.ReadFile(bakPath)
	if err != nil {
		t.Fatalf("expected backup file %s: %v", bakPath, err)
	}
	if string(bakBytes) != "CUSTOM REQUIREMENTS" {
		t.Fatalf("unexpected backup content: %q", string(bakBytes))
	}
}

func TestCheckDocsDetectsIssues(t *testing.T) {
	tmp := t.TempDir()
	adrDir := filepath.Join(tmp, "docs", "adr")
	if err := os.MkdirAll(adrDir, 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(tmp, "docs", "README.md"), []byte("- Scale: Large\n"), 0o644)
	_ = os.WriteFile(filepath.Join(adrDir, "ADR_INDEX.md"), []byte("# ADR Index\n| ID | Title | Status |\n| --- | --- | --- |\n| ADR-0002 | Ghost | Proposed |\n"), 0o644)
	_ = os.WriteFile(filepath.Join(adrDir, "ADR_0001_init.md"), []byte("# ADR 0001\n<!-- TODO -->\n"), 0o644)

	report, err := setup.CheckDocs(tmp, "docs")
	if err != nil {
		t.Fatalf("CheckDocs failed: %v", err)
	}
	if report.DetectedScale != setup.ScaleLarge {
		t.Fatalf("expected Large scale, got %s", report.DetectedScale)
	}
	if len(report.MissingRequiredFiles) == 0 {
		t.Fatalf("expected missing required files for Large")
	}
	if len(report.IndexIssues) != 2 {
		t.Fatalf("expected 2 ADR index issues, got %v", report.IndexIssues)
	}
	if report.TotalTodos != 1 {
		t.Fatalf("expected 1 TODO, got %d", report.TotalTodos)
	}
}

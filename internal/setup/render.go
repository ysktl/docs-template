package setup

import (
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"strings"
	"time"
)

const (
	claudeBlockStart = "<!-- docs-template:start -->"
	claudeBlockEnd   = "<!-- docs-template:end -->"
)

var nonSlugChars = regexp.MustCompile(`[^a-z0-9]+`)

// SanitizeSlug converts a title or slug input into a safe lowercase ASCII filename slug.
func SanitizeSlug(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = nonSlugChars.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		return "initial-architecture"
	}
	return s
}

func renderScaleReadme(content string, cfg SetupConfig) string {
	info, err := GetScaleInfo(cfg.Scale)
	label := string(cfg.Scale)
	if err == nil {
		label = info.Label
	}

	title := "# Project Documentation"
	if name := strings.TrimSpace(cfg.ProjectName); name != "" {
		title = fmt.Sprintf("# %s Documentation", name)
	}

	metaLines := []string{fmt.Sprintf("- Scale: %s", label)}
	if summary := strings.TrimSpace(cfg.ProjectSummary); summary != "" {
		metaLines = append(metaLines, fmt.Sprintf("- Overview: %s", singleLine(summary)))
	}
	metaBlock := strings.Join(metaLines, "\n")

	if strings.HasPrefix(content, "# Project Documentation") {
		rest := strings.TrimPrefix(content, "# Project Documentation")
		rest = strings.TrimLeft(rest, "\r\n")
		return title + "\n\n" + metaBlock + "\n\n" + rest
	}
	return title + "\n\n" + metaBlock + "\n\n" + content
}

func renderRequirements(content string, cfg SetupConfig) string {
	summary := strings.TrimSpace(cfg.ProjectSummary)
	if summary == "" {
		return content
	}
	switch cfg.Scale {
	case ScaleSmall:
		return strings.Replace(
			content,
			"<!-- TODO: このプロジェクトが解決する問題を 1〜3 文で書く。 -->",
			summary,
			1,
		)
	case ScaleMiddle, ScaleLarge:
		return strings.Replace(
			content,
			"- 目的: <!-- TODO -->",
			"- 目的: "+singleLine(summary),
			1,
		)
	default:
		return content
	}
}

func renderInstructions(fsys fs.FS, templateName string, cfg SetupConfig) (string, error) {
	raw, err := fs.ReadFile(fsys, templateName)
	if err != nil {
		return "", fmt.Errorf("read embedded %s: %w", templateName, err)
	}
	docsDir := strings.Trim(strings.TrimSpace(cfg.DocsSubdir), "/")
	if docsDir == "" {
		docsDir = "docs"
	}
	info, err := GetScaleInfo(cfg.Scale)
	if err != nil {
		return "", err
	}

	text := string(raw)
	text = strings.ReplaceAll(text, "<scale-dir>", docsDir)

	// Replace the generic template-repo intro with project-specific scale binding
	// so the AI does not waste tokens guessing the active scale.
	oldIntro := "このリポジトリは、プロジェクトの `docs/` 以下へ配置する設計文書テンプレートを管理する。\n依頼を受けたら、まず対象のスケール（Small / Middle / Large）と、変更対象の文書責務を確認する。"
	newIntro := fmt.Sprintf("このプロジェクトの設計文書は `%s/` 以下に配置されており、採用スケールは **%s** です。\n依頼を受けたら、変更対象の文書責務を確認してから該当ファイルのみを参照・更新する。", docsDir, info.Label)
	text = strings.Replace(text, oldIntro, newIntro, 1)

	// Filter scale-specific bullet lines in 編集可能なファイル to avoid listing files
	// that do not exist in Small or Middle projects.
	middleLine := fmt.Sprintf("- Middle の `%s/domain-model.md`、`contracts.md`、`testing.md`\n", docsDir)
	largeLine := fmt.Sprintf("- Large の `%s/domain-model.md`、`contracts.md`、`security.md`、`operations.md`、`testing.md`、`traceability.md`\n", docsDir)
	switch cfg.Scale {
	case ScaleSmall:
		text = strings.Replace(text, middleLine, "", 1)
		text = strings.Replace(text, largeLine, "", 1)
	case ScaleMiddle:
		text = strings.Replace(text, middleLine, fmt.Sprintf("- `%s/domain-model.md`、`%s/contracts.md`、`%s/testing.md`\n", docsDir, docsDir, docsDir), 1)
		text = strings.Replace(text, largeLine, "", 1)
	case ScaleLarge:
		text = strings.Replace(text, middleLine, "", 1)
		text = strings.Replace(text, largeLine, fmt.Sprintf("- `%s/domain-model.md`、`%s/contracts.md`、`%s/security.md`、`%s/operations.md`、`%s/testing.md`、`%s/traceability.md`\n", docsDir, docsDir, docsDir, docsDir, docsDir, docsDir), 1)
	}

	return text, nil
}

// MergeManagedBlock inserts or updates the managed docs-template section inside an existing instruction file.
func MergeManagedBlock(existingContent, renderedContent string) string {
	block := claudeBlockStart + "\n" + strings.TrimSpace(renderedContent) + "\n" + claudeBlockEnd + "\n"
	startIdx := strings.Index(existingContent, claudeBlockStart)
	endIdx := strings.Index(existingContent, claudeBlockEnd)
	if startIdx >= 0 && endIdx > startIdx {
		afterEnd := endIdx + len(claudeBlockEnd)
		prefix := existingContent[:startIdx]
		suffix := strings.TrimLeft(existingContent[afterEnd:], "\r\n")
		if suffix == "" {
			return prefix + block
		}
		return prefix + block + "\n" + suffix
	}

	trimmed := strings.TrimRight(existingContent, "\r\n")
	if trimmed == "" {
		return block
	}
	return trimmed + "\n\n" + block
}

// MergeClaudeBlock inserts or updates the managed docs-template section inside an existing CLAUDE.md.
func MergeClaudeBlock(existingContent, renderedClaude string) string {
	return MergeManagedBlock(existingContent, renderedClaude)
}

func renderInitialADR(fsys fs.FS, cfg SetupConfig, now time.Time) (filename string, adrContent string, indexContent string, err error) {
	tplPath := path.Join(string(cfg.Scale), "adr/ADR_TEMPLATE.md")
	tplBytes, err := fs.ReadFile(fsys, tplPath)
	if err != nil {
		return "", "", "", fmt.Errorf("read %s: %w", tplPath, err)
	}
	idxPath := path.Join(string(cfg.Scale), "adr/ADR_INDEX.md")
	idxBytes, err := fs.ReadFile(fsys, idxPath)
	if err != nil {
		return "", "", "", fmt.Errorf("read %s: %w", idxPath, err)
	}

	title := strings.TrimSpace(cfg.ADRTitle)
	if title == "" {
		title = "Initial Architecture"
	}
	slug := SanitizeSlug(cfg.ADRSlug)
	if strings.TrimSpace(cfg.ADRSlug) == "" {
		slug = SanitizeSlug(title)
	}
	status := strings.TrimSpace(cfg.ADRStatus)
	if status == "" {
		status = "Proposed"
	}
	dateStr := now.Format("2006-01-02")

	adr := string(tplBytes)
	adr = strings.Replace(adr, `id: "NNN"`, `id: "0001"`, 1)
	adr = strings.Replace(adr, `status: Proposed`, `status: `+status, 1)
	adr = strings.Replace(adr, `date: "YYYY-MM-DD"`, fmt.Sprintf(`date: "%s"`, dateStr), 1)
	adr = strings.Replace(adr, `# ADR NNN: Title`, fmt.Sprintf(`# ADR 0001: %s`, title), 1)

	if ctx := strings.TrimSpace(cfg.ADRContext); ctx != "" {
		adr = replaceFirstTodoLine(adr, "## Context", ctx)
	}
	if dec := strings.TrimSpace(cfg.ADRDecision); dec != "" {
		adr = replaceFirstTodoLine(adr, "## Decision", dec)
	}

	filename = fmt.Sprintf("ADR_0001_%s.md", slug)
	indexContent = updateADRIndex(string(idxBytes), cfg.Scale, filename, title, status)
	return filename, adr, indexContent, nil
}

func replaceFirstTodoLine(doc, heading, replacement string) string {
	idx := strings.Index(doc, heading)
	if idx < 0 {
		return doc
	}
	section := doc[idx:]
	todoStart := strings.Index(section, "<!-- TODO")
	if todoStart < 0 {
		return doc
	}
	todoEnd := strings.Index(section[todoStart:], "-->")
	if todoEnd < 0 {
		return doc
	}
	absStart := idx + todoStart
	absEnd := absStart + todoEnd + len("-->")
	return doc[:absStart] + replacement + doc[absEnd:]
}

func updateADRIndex(indexText string, scale Scale, filename, title, status string) string {
	link := fmt.Sprintf("[ADR-0001](%s)", filename)
	var row string
	switch scale {
	case ScaleLarge:
		row = fmt.Sprintf("| %s | %s | %s | - | architecture.md |", link, escapePipe(title), status)
	default:
		row = fmt.Sprintf("| %s | %s | %s | - |", link, escapePipe(title), status)
	}

	lines := strings.Split(indexText, "\n")
	replaced := false
	for i, line := range lines {
		if strings.Contains(line, "<!-- TODO") {
			lines[i] = row
			replaced = true
			break
		}
	}
	if !replaced {
		lines = append(lines, row)
	}
	return strings.Join(lines, "\n")
}

func escapePipe(s string) string {
	return strings.ReplaceAll(singleLine(s), "|", "\\|")
}

func singleLine(s string) string {
	fields := strings.Fields(strings.TrimSpace(s))
	return strings.Join(fields, " ")
}

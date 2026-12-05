package setup

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var (
	adrFilePattern  = regexp.MustCompile(`^ADR_(\d{4})_.+\.md$`)
	adrRowIDPattern = regexp.MustCompile(`ADR-(\d{4})`)
	scaleTagPattern = regexp.MustCompile(`(?im)^(?:- )?Scale:\s*(Small|Middle|Large)\b`)
)

// ResolvePath expands a leading "~" and returns a clean absolute path.
func ResolvePath(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return os.Getwd()
	}
	if trimmed == "~" || strings.HasPrefix(trimmed, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		if trimmed == "~" {
			trimmed = home
		} else {
			trimmed = filepath.Join(home, trimmed[2:])
		}
	}
	return filepath.Abs(trimmed)
}

// InspectTarget inspects the target repository and its existing docs/instruction file state.
func InspectTarget(targetDir, docsSubdir string) (TargetInfo, error) {
	resolved, err := ResolvePath(targetDir)
	if err != nil {
		return TargetInfo{}, err
	}
	if strings.TrimSpace(docsSubdir) == "" {
		docsSubdir = "docs"
	}

	info := TargetInfo{
		ResolvedDir: resolved,
		DocsDir:     filepath.Join(resolved, docsSubdir),
	}

	stat, err := os.Stat(resolved)
	if err != nil {
		if os.IsNotExist(err) {
			return info, nil
		}
		return info, err
	}
	info.Exists = true
	info.IsDir = stat.IsDir()
	if !info.IsDir {
		return info, nil
	}

	info.IsGitRepo, info.GitBranch = detectGitRepo(resolved)
	info.RootClaudeExists = fileExists(filepath.Join(resolved, "CLAUDE.md"))
	info.DocsClaudeExists = fileExists(filepath.Join(info.DocsDir, "CLAUDE.md"))
	info.RootAgentsExists = fileExists(filepath.Join(resolved, "AGENTS.md"))
	info.DocsAgentsExists = fileExists(filepath.Join(info.DocsDir, "AGENTS.md"))

	if docsStat, err := os.Stat(info.DocsDir); err == nil && docsStat.IsDir() {
		info.DocsExists = true
		info.ExistingDocs = collectRelativeFiles(info.DocsDir)
		info.DetectedScale = detectScaleInDocs(info.DocsDir, info.ExistingDocs)
	}

	return info, nil
}

// CheckDocs validates an installed docs/ directory against template rules and ADR_RULES.md.
func CheckDocs(targetDir, docsSubdir string) (CheckReport, error) {
	tInfo, err := InspectTarget(targetDir, docsSubdir)
	if err != nil {
		return CheckReport{}, err
	}

	report := CheckReport{
		DocsDir:       tInfo.DocsDir,
		Exists:        tInfo.DocsExists,
		DetectedScale: tInfo.DetectedScale,
	}
	if !tInfo.DocsExists {
		return report, nil
	}

	if report.DetectedScale == "" {
		report.DetectedScale = ScaleSmall
	}

	scaleInfo, err := GetScaleInfo(report.DetectedScale)
	if err == nil {
		existingSet := make(map[string]struct{}, len(tInfo.ExistingDocs))
		for _, f := range tInfo.ExistingDocs {
			existingSet[f] = struct{}{}
		}
		for _, req := range scaleInfo.CoreDocs {
			if _, ok := existingSet[req]; !ok {
				report.MissingRequiredFiles = append(report.MissingRequiredFiles, req)
			}
		}
	}

	// Verify implementation.md remains a concise entry point to specs/.
	implPath := filepath.Join(tInfo.DocsDir, "implementation.md")
	if data, err := os.ReadFile(implPath); err == nil {
		lines := countNonEmptyLines(string(data))
		report.ImplementationLines = lines
		if lines > 12 {
			report.ImplementationWarning = true
		}
	}

	// Verify ADR files and ADR_INDEX.md consistency (rules E-1, F-1).
	report.ADRFiles, report.IndexIssues = checkADRConsistency(tInfo.DocsDir)

	// Count remaining <!-- TODO markers per markdown file.
	for _, rel := range tInfo.ExistingDocs {
		if !strings.HasSuffix(strings.ToLower(rel), ".md") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(tInfo.DocsDir, filepath.FromSlash(rel)))
		if err != nil {
			continue
		}
		cnt := strings.Count(string(data), "<!-- TODO")
		if cnt > 0 {
			report.TodoCounts = append(report.TodoCounts, TodoCount{RelPath: rel, Count: cnt})
			report.TotalTodos += cnt
		}
	}

	return report, nil
}

func detectGitRepo(dir string) (bool, string) {
	gitPath := filepath.Join(dir, ".git")
	if _, err := os.Stat(gitPath); err != nil {
		return false, ""
	}
	headPath := filepath.Join(gitPath, "HEAD")
	data, err := os.ReadFile(headPath)
	if err != nil {
		return true, ""
	}
	head := strings.TrimSpace(string(data))
	const prefix = "ref: refs/heads/"
	if strings.HasPrefix(head, prefix) {
		return true, strings.TrimPrefix(head, prefix)
	}
	if len(head) >= 7 {
		return true, head[:7]
	}
	return true, ""
}

func fileExists(path string) bool {
	stat, err := os.Stat(path)
	return err == nil && !stat.IsDir()
}

func collectRelativeFiles(root string) []string {
	var files []string
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		rel, relErr := filepath.Rel(root, p)
		if relErr != nil {
			return nil
		}
		files = append(files, filepath.ToSlash(rel))
		return nil
	})
	sort.Strings(files)
	return files
}

func detectScaleInDocs(docsDir string, existing []string) Scale {
	if data, err := os.ReadFile(filepath.Join(docsDir, "README.md")); err == nil {
		if match := scaleTagPattern.FindStringSubmatch(string(data)); len(match) == 2 {
			return Scale(strings.ToLower(match[1]))
		}
	}

	has := make(map[string]bool, len(existing))
	for _, f := range existing {
		has[f] = true
	}
	if has["security.md"] || has["operations.md"] || has["traceability.md"] {
		return ScaleLarge
	}
	if has["domain-model.md"] || has["contracts.md"] || has["testing.md"] {
		return ScaleMiddle
	}
	if len(existing) > 0 {
		return ScaleSmall
	}
	return ""
}

func countNonEmptyLines(s string) int {
	count := 0
	for _, line := range strings.Split(s, "\n") {
		if strings.TrimSpace(line) != "" {
			count++
		}
	}
	return count
}

func checkADRConsistency(docsDir string) ([]string, []string) {
	adrDir := filepath.Join(docsDir, "adr")
	entries, err := os.ReadDir(adrDir)
	if err != nil {
		return nil, nil
	}

	var adrFiles []string
	fileIDs := make(map[string]string)
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if m := adrFilePattern.FindStringSubmatch(name); len(m) == 2 {
			adrFiles = append(adrFiles, name)
			fileIDs[m[1]] = name
		}
	}
	sort.Strings(adrFiles)

	indexBytes, err := os.ReadFile(filepath.Join(adrDir, "ADR_INDEX.md"))
	if err != nil {
		if len(adrFiles) > 0 {
			return adrFiles, []string{"adr/ADR_INDEX.md が見つかりません"}
		}
		return adrFiles, nil
	}
	indexText := string(indexBytes)

	var issues []string
	for id, fname := range fileIDs {
		if !strings.Contains(indexText, "ADR-"+id) && !strings.Contains(indexText, fname) {
			issues = append(issues, fmt.Sprintf("%s (ADR-%s) が ADR_INDEX.md に未登録です", fname, id))
		}
	}

	for _, line := range strings.Split(indexText, "\n") {
		if !strings.HasPrefix(strings.TrimSpace(line), "|") || strings.Contains(line, "<!-- TODO") {
			continue
		}
		if m := adrRowIDPattern.FindStringSubmatch(line); len(m) == 2 {
			if _, ok := fileIDs[m[1]]; !ok {
				issues = append(issues, fmt.Sprintf("ADR_INDEX.md の ADR-%s に対応するファイルがありません", m[1]))
			}
		}
	}
	sort.Strings(issues)
	return adrFiles, issues
}

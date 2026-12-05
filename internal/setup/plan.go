package setup

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// BuildPlan computes all file operations required by cfg without modifying the filesystem.
func BuildPlan(fsys fs.FS, cfg SetupConfig, now time.Time) (*SetupPlan, error) {
	if _, err := GetScaleInfo(cfg.Scale); err != nil {
		return nil, err
	}
	if strings.TrimSpace(cfg.DocsSubdir) == "" {
		cfg.DocsSubdir = "docs"
	}
	if cfg.ConflictPolicy == "" {
		cfg.ConflictPolicy = ConflictSkip
	}
	if cfg.ClaudePlacement == "" {
		cfg.ClaudePlacement = ClaudeInDocs
	}

	targetInfo, err := InspectTarget(cfg.TargetDir, cfg.DocsSubdir)
	if err != nil {
		return nil, err
	}
	if !targetInfo.Exists || !targetInfo.IsDir {
		return nil, fmt.Errorf("対象ディレクトリが存在しません: %s", targetInfo.ResolvedDir)
	}

	plan := &SetupPlan{
		Config:      cfg,
		Target:      targetInfo,
		GeneratedAt: now,
	}

	scaleRoot := string(cfg.Scale)
	var templateFiles []string
	err = fs.WalkDir(fsys, scaleRoot, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() {
			return walkErr
		}
		templateFiles = append(templateFiles, p)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk embedded templates: %w", err)
	}
	sort.Strings(templateFiles)

	var adrFilename, adrContent, updatedIndex string
	if cfg.CreateInitialADR {
		adrFilename, adrContent, updatedIndex, err = renderInitialADR(fsys, cfg, now)
		if err != nil {
			return nil, err
		}
	}

	for _, srcPath := range templateFiles {
		relInsideScale := strings.TrimPrefix(srcPath, scaleRoot+"/")
		rawBytes, readErr := fs.ReadFile(fsys, srcPath)
		if readErr != nil {
			return nil, fmt.Errorf("read %s: %w", srcPath, readErr)
		}
		content := string(rawBytes)
		reason := "テンプレートから配置"

		switch relInsideScale {
		case "README.md":
			content = renderScaleReadme(content, cfg)
			reason = "プロジェクト情報とスケールを反映"
		case "requirements.md":
			content = renderRequirements(content, cfg)
			if strings.TrimSpace(cfg.ProjectSummary) != "" {
				reason = "プロジェクト概要を反映"
			}
		case "adr/ADR_INDEX.md":
			if cfg.CreateInitialADR {
				content = updatedIndex
				reason = "ADR-0001 を一覧へ登録"
			}
		}

		relOut := path.Join(cfg.DocsSubdir, relInsideScale)
		destPath := filepath.Join(targetInfo.ResolvedDir, filepath.FromSlash(relOut))
		plan.addFile(relOut, destPath, content, reason, cfg.ConflictPolicy)
	}

	if cfg.CreateInitialADR {
		relOut := path.Join(cfg.DocsSubdir, "adr", adrFilename)
		destPath := filepath.Join(targetInfo.ResolvedDir, filepath.FromSlash(relOut))
		plan.addFile(relOut, destPath, adrContent, "初期 ADR を作成", cfg.ConflictPolicy)
	}

	if cfg.ClaudePlacement != ClaudeSkip {
		claudeContent, claudeErr := renderClaudeInstructions(fsys, cfg)
		if claudeErr != nil {
			return nil, claudeErr
		}
		switch cfg.ClaudePlacement {
		case ClaudeInDocs:
			relOut := path.Join(cfg.DocsSubdir, "CLAUDE.md")
			destPath := filepath.Join(targetInfo.ResolvedDir, filepath.FromSlash(relOut))
			plan.addFile(relOut, destPath, claudeContent, "選択スケールに最適化した AI 指示書", cfg.ConflictPolicy)
		case ClaudeInRoot:
			destPath := filepath.Join(targetInfo.ResolvedDir, "CLAUDE.md")
			if existing, readErr := os.ReadFile(destPath); readErr == nil {
				merged := MergeClaudeBlock(string(existing), claudeContent)
				plan.Items = append(plan.Items, PlannedFile{
					RelPath:        "CLAUDE.md",
					DestPath:       destPath,
					Action:         ActionAppend,
					Reason:         "既存 CLAUDE.md に管理ブロックを安全に追記/更新",
					Content:        merged,
					ExistingExists: true,
				})
				plan.Counts.Append++
			} else {
				plan.addFile("CLAUDE.md", destPath, claudeContent, "選択スケールに最適化した AI 指示書", cfg.ConflictPolicy)
			}
		}
	}

	return plan, nil
}

func (p *SetupPlan) addFile(relPath, destPath, content, reason string, policy ConflictPolicy) {
	exists := fileExists(destPath)
	action := ActionCreate
	if exists {
		switch policy {
		case ConflictSkip:
			action = ActionSkip
			reason = "既存ファイルを保護するためスキップ"
		case ConflictBackup:
			action = ActionBackupOverwrite
			reason = "既存ファイルを .bak 退避して上書き"
		case ConflictOverwrite:
			action = ActionOverwrite
			reason = "既存ファイルを上書き"
		}
	}

	p.Items = append(p.Items, PlannedFile{
		RelPath:        relPath,
		DestPath:       destPath,
		Action:         action,
		Reason:         reason,
		Content:        content,
		ExistingExists: exists,
	})

	switch action {
	case ActionCreate:
		p.Counts.Create++
	case ActionSkip:
		p.Counts.Skip++
	case ActionBackupOverwrite:
		p.Counts.BackupOverwrite++
	case ActionOverwrite:
		p.Counts.Overwrite++
	case ActionAppend:
		p.Counts.Append++
	}
}

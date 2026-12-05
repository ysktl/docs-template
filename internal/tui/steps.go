package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ysktl/docs-template/internal/setup"
)

// --- Step 1: Target Repository ---

func (m Model) updateTarget(msg tea.Msg) (tea.Model, tea.Cmd) {
	maxFocus := 2
	if m.targetInfo.DocsExists {
		maxFocus = 3
	}

	if k, ok := msg.(tea.KeyMsg); ok {
		switch k.String() {
		case "tab", "down":
			m.targetFocus = (m.targetFocus + 1) % (maxFocus + 1)
			m.syncTargetFocus()
			return m, nil
		case "shift+tab", "up":
			m.targetFocus = (m.targetFocus + maxFocus) % (maxFocus + 1)
			m.syncTargetFocus()
			return m, nil
		case "q":
			if m.targetFocus >= 2 {
				return m, tea.Quit
			}
		case "enter":
			if m.targetFocus == 3 && m.targetInfo.DocsExists {
				m.runCheck(StepTarget)
				return m, nil
			}
			if m.targetFocus == 0 {
				m.refreshTargetInfo()
			}
			if m.canProceedFromTarget() {
				m.step = StepScale
				m.blurTargetInputs()
				return m, nil
			}
			return m, nil
		}
	}

	var cmd tea.Cmd
	switch m.targetFocus {
	case 0:
		prev := m.targetInput.Value()
		m.targetInput, cmd = m.targetInput.Update(msg)
		if m.targetInput.Value() != prev {
			m.refreshTargetInfo()
		}
	case 1:
		prev := m.subdirInput.Value()
		m.subdirInput, cmd = m.subdirInput.Update(msg)
		if m.subdirInput.Value() != prev {
			m.refreshTargetInfo()
		}
	}
	return m, cmd
}

func (m *Model) syncTargetFocus() {
	m.targetInput.Blur()
	m.subdirInput.Blur()
	if m.targetFocus == 0 {
		m.targetInput.Focus()
	} else if m.targetFocus == 1 {
		m.subdirInput.Focus()
	}
}

func (m *Model) blurTargetInputs() {
	m.targetInput.Blur()
	m.subdirInput.Blur()
}

func (m Model) canProceedFromTarget() bool {
	return m.inspectErr == "" && m.targetInfo.Exists && m.targetInfo.IsDir
}

func (m Model) viewTarget() string {
	var b strings.Builder
	b.WriteString(m.theme.title.Render("Step 1: 対象リポジトリと配置先を指定"))
	b.WriteString("\n")
	b.WriteString(m.theme.muted.Render("既存ファイルは自動で検査され、確認なしで上書きされることはありません。"))
	b.WriteString("\n\n")

	b.WriteString(m.theme.label.Render("リポジトリパス:") + "\n")
	b.WriteString(m.targetInput.View() + "\n\n")

	b.WriteString(m.theme.label.Render("配置サブディレクトリ (通常 docs):") + "\n")
	b.WriteString(m.subdirInput.View() + "\n\n")

	// Live inspection card
	var status strings.Builder
	status.WriteString(m.theme.label.Render("対象ディレクトリの検査結果") + "\n")
	if m.inspectErr != "" {
		status.WriteString(m.theme.err.Render("✗ エラー: " + m.inspectErr))
	} else if !m.targetInfo.Exists {
		status.WriteString(m.theme.err.Render("✗ ディレクトリが存在しません: " + m.targetInfo.ResolvedDir))
	} else if !m.targetInfo.IsDir {
		status.WriteString(m.theme.err.Render("✗ ファイルでありディレクトリではありません: " + m.targetInfo.ResolvedDir))
	} else {
		status.WriteString(m.theme.ok.Render("✓ ディレクトリ確認: ") + m.targetInfo.ResolvedDir + "\n")
		if m.targetInfo.IsGitRepo {
			branch := m.targetInfo.GitBranch
			if branch == "" {
				branch = "detached"
			}
			status.WriteString(m.theme.ok.Render("✓ Git リポジトリ ") + m.theme.muted.Render("(branch: "+branch+")") + "\n")
		} else {
			status.WriteString(m.theme.warn.Render("! Git リポジトリではありません（続行可能）") + "\n")
		}
		if m.targetInfo.DocsExists {
			scaleStr := string(m.targetInfo.DetectedScale)
			if scaleStr == "" {
				scaleStr = "不明"
			}
			status.WriteString(m.theme.warn.Render(fmt.Sprintf("! %s/ が既に存在します (%d ファイル / 推定スケール: %s)",
				m.cfg.DocsSubdir, len(m.targetInfo.ExistingDocs), scaleStr)) + "\n")
		} else {
			status.WriteString(m.theme.muted.Render(fmt.Sprintf("• %s/ はまだ存在しません（新規作成）", m.cfg.DocsSubdir)) + "\n")
		}
		if m.targetInfo.RootClaudeExists {
			status.WriteString(m.theme.muted.Render("• ルート CLAUDE.md が存在します（選択時は安全追記が可能）") + "\n")
		} else {
			status.WriteString(m.theme.muted.Render("• ルート CLAUDE.md は未作成です") + "\n")
		}
		if m.targetInfo.RootAgentsExists {
			status.WriteString(m.theme.muted.Render("• ルート AGENTS.md が存在します（選択時は安全追記が可能）"))
		} else {
			status.WriteString(m.theme.muted.Render("• ルート AGENTS.md は未作成です"))
		}
	}

	b.WriteString(m.theme.card.Width(m.cardWidth()).Render(status.String()))
	b.WriteString("\n\n")

	nextLabel := "次へ: スケール診断 →"
	if !m.canProceedFromTarget() {
		nextLabel = "次へ (有効なディレクトリを指定してください)"
	}
	btns := []string{m.renderButton(nextLabel, m.targetFocus == 2)}
	if m.targetInfo.DocsExists {
		btns = append(btns, m.renderButton("既存 docs/ を診断", m.targetFocus == 3))
	}
	b.WriteString(strings.Join(btns, "  "))
	b.WriteString("\n")
	b.WriteString(m.theme.footer.Render("Tab/↑↓: 移動  •  Enter: 次へ  •  Ctrl+C: 終了"))
	return b.String()
}

// --- Step 2: Scale Assessment & Selection ---

var scaleQuestions = []string{
	"複数モジュール、または複数担当者で設計境界を分けたい",
	"外部サービス連携・DB等の永続化・API/データ契約がある",
	"複数の実行環境や複数チームでの変更調整が必要",
	"高可用性・セキュリティ要件・障害/変更追跡性が重要",
}

func (m Model) updateScale(msg tea.Msg) (tea.Model, tea.Cmd) {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch k.String() {
	case "esc":
		m.step = StepTarget
		m.targetFocus = 0
		m.syncTargetFocus()
		return m, nil
	case "q":
		return m, tea.Quit
	case "up", "k":
		m.scaleFocus = (m.scaleFocus + 5) % 6
	case "down", "j", "tab":
		m.scaleFocus = (m.scaleFocus + 1) % 6
	case "shift+tab":
		m.scaleFocus = (m.scaleFocus + 5) % 6
	case "1":
		m.setScaleManual(0)
	case "2":
		m.setScaleManual(1)
	case "3":
		m.setScaleManual(2)
	case "left", "h":
		if m.scaleFocus == 4 {
			m.setScaleManual((m.scaleCursorIdx + 2) % 3)
		}
	case "right", "l":
		if m.scaleFocus == 4 {
			m.setScaleManual((m.scaleCursorIdx + 1) % 3)
		}
	case " ":
		if m.scaleFocus >= 0 && m.scaleFocus <= 3 {
			m.toggleScaleQuestion(m.scaleFocus)
		} else if m.scaleFocus == 4 {
			m.setScaleManual((m.scaleCursorIdx + 1) % 3)
		}
	case "n":
		m.goToProjectStep()
	case "enter":
		if m.scaleFocus >= 0 && m.scaleFocus <= 3 {
			m.toggleScaleQuestion(m.scaleFocus)
		} else {
			m.goToProjectStep()
		}
	}
	return m, nil
}

func (m *Model) toggleScaleQuestion(idx int) {
	switch idx {
	case 0:
		m.assessment.MultiModuleOrMaintainer = !m.assessment.MultiModuleOrMaintainer
	case 1:
		m.assessment.ExternalOrPersistence = !m.assessment.ExternalOrPersistence
	case 2:
		m.assessment.MultiEnvOrTeam = !m.assessment.MultiEnvOrTeam
	case 3:
		m.assessment.HighAvailabilitySecurity = !m.assessment.HighAvailabilitySecurity
	}
	m.scaleManual = false
	rec, _ := setup.RecommendScale(m.assessment)
	m.cfg.Scale = rec
	m.scaleCursorIdx = scaleToIdx(rec)
}

func (m *Model) setScaleManual(idx int) {
	scales := setup.AllScales()
	m.scaleCursorIdx = idx
	m.cfg.Scale = scales[idx]
	m.scaleManual = true
}

func (m *Model) goToProjectStep() {
	m.step = StepProject
	m.projectFocus = 0
	m.projectNameInput.Focus()
	m.projectSummaryInput.Blur()
}

func scaleToIdx(s setup.Scale) int {
	switch s {
	case setup.ScaleMiddle:
		return 1
	case setup.ScaleLarge:
		return 2
	default:
		return 0
	}
}

func (m Model) viewScale() string {
	var b strings.Builder
	b.WriteString(m.theme.title.Render("Step 2: プロジェクト規模 (Small / Middle / Large)"))
	b.WriteString("\n")
	b.WriteString(m.theme.muted.Render("迷う場合は Small から始め、必要になった段階で上位スケールへ移行できます。"))
	b.WriteString("\n\n")

	recScale, recReason := setup.RecommendScale(m.assessment)
	checks := []bool{
		m.assessment.MultiModuleOrMaintainer,
		m.assessment.ExternalOrPersistence,
		m.assessment.MultiEnvOrTeam,
		m.assessment.HighAvailabilitySecurity,
	}

	var qCard strings.Builder
	qCard.WriteString(m.theme.label.Render("規模診断チェック (Space/Enter で切替):") + "\n")
	for i, q := range scaleQuestions {
		cursor := "  "
		if m.scaleFocus == i {
			cursor = m.theme.accent.Render("▸ ")
		}
		box := "[ ]"
		if checks[i] {
			box = m.theme.ok.Render("[x]")
		}
		qCard.WriteString(fmt.Sprintf("%s%s %s\n", cursor, box, q))
	}
	qCard.WriteString("\n" + m.theme.accent.Render("診断結果: ") + recReason)
	b.WriteString(m.theme.card.Width(m.cardWidth()).Render(qCard.String()))
	b.WriteString("\n\n")

	// Scale selector row
	cursor := "  "
	if m.scaleFocus == 4 {
		cursor = m.theme.accent.Render("▸ ")
	}
	b.WriteString(cursor + m.theme.label.Render("採用スケール: "))
	scales := setup.AllScales()
	pills := make([]string, 0, len(scales))
	for i, s := range scales {
		info, _ := setup.GetScaleInfo(s)
		lbl := fmt.Sprintf("%d:%s", i+1, info.Label)
		if s == recScale {
			lbl += "*"
		}
		if m.cfg.Scale == s {
			pills = append(pills, m.theme.buttonFocus.Render(lbl))
		} else {
			pills = append(pills, m.theme.button.Render(lbl))
		}
	}
	b.WriteString(strings.Join(pills, " "))
	if m.scaleManual {
		b.WriteString(" " + m.theme.muted.Render("(手動選択中 / *は診断推奨)"))
	}
	b.WriteString("\n\n")

	// Preview of included documents
	info, _ := setup.GetScaleInfo(m.cfg.Scale)
	var preview strings.Builder
	preview.WriteString(m.theme.label.Render(fmt.Sprintf("%s 構成に含まれる文書 (%d ファイル + adr/運用ファイル):", info.Label, len(info.CoreDocs))) + "\n")
	preview.WriteString(m.theme.muted.Render(info.Summary) + "\n")
	preview.WriteString(strings.Join(info.CoreDocs, ", "))
	b.WriteString(m.theme.cardActive.Width(m.cardWidth()).Render(preview.String()))
	b.WriteString("\n\n")

	b.WriteString(m.renderButton("次へ: プロジェクト概要 →", m.scaleFocus == 5))
	b.WriteString("\n")
	b.WriteString(m.theme.footer.Render("↑↓: 移動  •  Space: 切替  •  ←→ / 1-3: 規模変更  •  n: 次へ  •  Esc: 戻る"))
	return b.String()
}

// --- Step 3: Project Metadata ---

func (m Model) updateProject(msg tea.Msg) (tea.Model, tea.Cmd) {
	if k, ok := msg.(tea.KeyMsg); ok {
		switch k.String() {
		case "esc":
			m.step = StepScale
			m.projectNameInput.Blur()
			m.projectSummaryInput.Blur()
			return m, nil
		case "tab", "down":
			m.projectFocus = (m.projectFocus + 1) % 3
			m.syncProjectFocus()
			return m, nil
		case "shift+tab", "up":
			m.projectFocus = (m.projectFocus + 2) % 3
			m.syncProjectFocus()
			return m, nil
		case "enter":
			if m.projectFocus == 0 {
				m.projectFocus = 1
				m.syncProjectFocus()
				return m, nil
			}
			m.step = StepOptions
			m.optionsFocus = 0
			m.projectNameInput.Blur()
			m.projectSummaryInput.Blur()
			return m, nil
		}
	}

	var cmd tea.Cmd
	switch m.projectFocus {
	case 0:
		m.projectNameInput, cmd = m.projectNameInput.Update(msg)
	case 1:
		m.projectSummaryInput, cmd = m.projectSummaryInput.Update(msg)
	}
	return m, cmd
}

func (m *Model) syncProjectFocus() {
	m.projectNameInput.Blur()
	m.projectSummaryInput.Blur()
	if m.projectFocus == 0 {
		m.projectNameInput.Focus()
	} else if m.projectFocus == 1 {
		m.projectSummaryInput.Focus()
	}
}

func (m Model) viewProject() string {
	var b strings.Builder
	b.WriteString(m.theme.title.Render("Step 3: プロジェクト基本情報"))
	b.WriteString("\n")
	b.WriteString(m.theme.muted.Render("入力内容は docs/README.md と requirements.md へ反映され、AI の初期読込トークンを削減します。"))
	b.WriteString("\n\n")

	b.WriteString(m.theme.label.Render("プロジェクト名:") + "\n")
	b.WriteString(m.projectNameInput.View() + "\n\n")

	b.WriteString(m.theme.label.Render("1〜3 文の概要 (空欄でも続行可):") + "\n")
	b.WriteString(m.projectSummaryInput.View() + "\n\n")

	b.WriteString(m.renderButton("次へ: 初期 ADR・AI 指示書・安全性設定 →", m.projectFocus == 2))
	b.WriteString("\n")
	b.WriteString(m.theme.footer.Render("Tab/↑↓: 移動  •  Enter: 次へ  •  Esc: 戻る"))
	return b.String()
}

// --- Step 4: Initial ADR, CLAUDE.md / AGENTS.md, Conflict Policy ---

func (m Model) updateOptions(msg tea.Msg) (tea.Model, tea.Cmd) {
	if k, ok := msg.(tea.KeyMsg); ok {
		switch k.String() {
		case "esc":
			m.goToProjectStep()
			m.adrTitleInput.Blur()
			m.adrSlugInput.Blur()
			return m, nil
		case "tab", "down":
			m.moveOptionsFocus(1)
			return m, nil
		case "shift+tab", "up":
			m.moveOptionsFocus(-1)
			return m, nil
		case "left", "h":
			if !m.isOptionsTextFocused() {
				m.cycleOption(m.optionsFocus, -1)
				return m, nil
			}
		case "right", "l":
			if !m.isOptionsTextFocused() {
				m.cycleOption(m.optionsFocus, 1)
				return m, nil
			}
		case " ":
			if !m.isOptionsTextFocused() {
				m.cycleOption(m.optionsFocus, 1)
				return m, nil
			}
		case "n":
			if !m.isOptionsTextFocused() {
				m.goToReviewStep()
				return m, nil
			}
		case "enter":
			switch m.optionsFocus {
			case 0:
				m.cfg.CreateInitialADR = !m.cfg.CreateInitialADR
			case 1, 2:
				m.moveOptionsFocus(1)
			case 3, 4, 5, 6:
				m.cycleOption(m.optionsFocus, 1)
			case 7:
				m.goToReviewStep()
			}
			return m, nil
		}
	}

	var cmd tea.Cmd
	switch m.optionsFocus {
	case 1:
		m.adrTitleInput, cmd = m.adrTitleInput.Update(msg)
	case 2:
		m.adrSlugInput, cmd = m.adrSlugInput.Update(msg)
	}
	return m, cmd
}

func (m *Model) moveOptionsFocus(delta int) {
	for i := 0; i < 8; i++ {
		m.optionsFocus = (m.optionsFocus + delta + 8) % 8
		if m.cfg.CreateInitialADR || m.optionsFocus < 1 || m.optionsFocus > 3 {
			break
		}
	}
	m.adrTitleInput.Blur()
	m.adrSlugInput.Blur()
	if m.optionsFocus == 1 {
		m.adrTitleInput.Focus()
	} else if m.optionsFocus == 2 {
		m.adrSlugInput.Focus()
	}
}

func (m Model) isOptionsTextFocused() bool {
	return m.optionsFocus == 1 || m.optionsFocus == 2
}

func (m *Model) cycleOption(focus, dir int) {
	switch focus {
	case 0:
		m.cfg.CreateInitialADR = !m.cfg.CreateInitialADR
	case 3:
		if m.cfg.ADRStatus == "Accepted" {
			m.cfg.ADRStatus = "Proposed"
		} else {
			m.cfg.ADRStatus = "Accepted"
		}
	case 4:
		placements := []setup.InstructionPlacement{setup.PlacementInDocs, setup.PlacementInRoot, setup.PlacementSkip}
		m.cfg.ClaudePlacement = cycleEnum(placements, m.cfg.ClaudePlacement, dir)
	case 5:
		placements := []setup.InstructionPlacement{setup.PlacementInDocs, setup.PlacementInRoot, setup.PlacementSkip}
		m.cfg.AgentsPlacement = cycleEnum(placements, m.cfg.AgentsPlacement, dir)
	case 6:
		policies := []setup.ConflictPolicy{setup.ConflictSkip, setup.ConflictBackup, setup.ConflictOverwrite}
		m.cfg.ConflictPolicy = cycleEnum(policies, m.cfg.ConflictPolicy, dir)
	}
}

func cycleEnum[T comparable](items []T, cur T, dir int) T {
	for i, item := range items {
		if item == cur {
			return items[(i+dir+len(items))%len(items)]
		}
	}
	return items[0]
}

func (m *Model) goToReviewStep() {
	m.adrTitleInput.Blur()
	m.adrSlugInput.Blur()
	m.buildReviewPlan()
	m.reviewFocus = 0
	m.step = StepReview
}

func (m Model) viewOptions() string {
	var b strings.Builder
	b.WriteString(m.theme.title.Render("Step 4: 初期 ADR・AI 指示書・既存ファイル保護"))
	b.WriteString("\n\n")

	rowCursor := func(idx int) string {
		if m.optionsFocus == idx {
			return m.theme.accent.Render("▸ ")
		}
		return "  "
	}

	adrToggle := "[ ] 作成しない"
	if m.cfg.CreateInitialADR {
		adrToggle = m.theme.ok.Render("[x] ADR-0001 を作成し ADR_INDEX.md へ自動登録する")
	}
	b.WriteString(rowCursor(0) + m.theme.label.Render("初期 ADR: ") + adrToggle + "\n")

	if m.cfg.CreateInitialADR {
		b.WriteString(rowCursor(1) + "  タイトル: " + m.adrTitleInput.View() + "\n")
		b.WriteString(rowCursor(2) + "  スラッグ: " + m.adrSlugInput.View() + "\n")
		slugPreview := setup.SanitizeSlug(m.adrSlugInput.Value())
		if strings.TrimSpace(m.adrSlugInput.Value()) == "" {
			slugPreview = setup.SanitizeSlug(m.adrTitleInput.Value())
		}
		b.WriteString("    " + m.theme.muted.Render(fmt.Sprintf("出力ファイル: %s/adr/ADR_0001_%s.md", m.cfg.DocsSubdir, slugPreview)) + "\n")
		b.WriteString(rowCursor(3) + "  初期状態: " + m.theme.accent.Render(m.cfg.ADRStatus) + m.theme.muted.Render(" (Space/←→で Proposed/Accepted 切替)") + "\n")
	}
	b.WriteString("\n")

	b.WriteString(rowCursor(4) + m.theme.label.Render("CLAUDE.md の配置: ") + describeInstructionPlacement("CLAUDE.md", m.cfg.DocsSubdir, m.cfg.ClaudePlacement) + "\n")
	b.WriteString(rowCursor(5) + m.theme.label.Render("AGENTS.md の配置: ") + describeInstructionPlacement("AGENTS.md", m.cfg.DocsSubdir, m.cfg.AgentsPlacement) + "\n")
	b.WriteString(rowCursor(6) + m.theme.label.Render("既存ファイルの競合処理: ") + describeConflictPolicy(m.cfg.ConflictPolicy) + "\n\n")

	b.WriteString(m.renderButton("次へ: 実行プランを確認 →", m.optionsFocus == 7))
	b.WriteString("\n")
	b.WriteString(m.theme.footer.Render("↑↓/Tab: 移動  •  Space/←→: 切替  •  n: 確認画面へ  •  Esc: 戻る"))
	return b.String()
}

func describeInstructionPlacement(fileName, docsSubdir string, p setup.InstructionPlacement) string {
	switch p {
	case setup.PlacementInDocs:
		return fmt.Sprintf("%s/%s に配置 [推奨: 選択スケール用に最適化]", docsSubdir, fileName)
	case setup.PlacementInRoot:
		return fmt.Sprintf("リポジトリ直下 %s (既存時は管理ブロックを安全追記)", fileName)
	default:
		return "配置しない (スキップ)"
	}
}

func describeConflictPolicy(p setup.ConflictPolicy) string {
	switch p {
	case setup.ConflictSkip:
		return "既存ファイルをスキップ [安全・デフォルト]"
	case setup.ConflictBackup:
		return "既存を .bak.<時刻> へ退避してから上書き"
	default:
		return "既存ファイルを上書き (注意)"
	}
}

// --- Step 5: Review Plan & Dry-Run ---

func (m Model) updateReview(msg tea.Msg) (tea.Model, tea.Cmd) {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch k.String() {
	case "esc":
		m.step = StepOptions
		m.optionsFocus = 7
		return m, nil
	case "up", "k":
		if m.reviewScroll > 0 {
			m.reviewScroll--
		}
	case "down", "j":
		if m.plan != nil && m.reviewScroll < max(0, len(m.plan.Items)-m.reviewWindowSize()) {
			m.reviewScroll++
		}
	case "left", "shift+tab":
		m.reviewFocus = (m.reviewFocus + 2) % 3
	case "right", "tab":
		m.reviewFocus = (m.reviewFocus + 1) % 3
	case "d":
		m.cfg.DryRun = !m.cfg.DryRun
	case "y":
		m.executeCurrentPlan()
	case "enter":
		switch m.reviewFocus {
		case 0:
			m.executeCurrentPlan()
		case 1:
			m.cfg.DryRun = !m.cfg.DryRun
		case 2:
			m.step = StepOptions
			m.optionsFocus = 7
		}
	}
	return m, nil
}

func (m Model) reviewWindowSize() int {
	avail := m.height - 18
	if avail < 6 {
		return 6
	}
	if avail > 16 {
		return 16
	}
	return avail
}

func (m *Model) executeCurrentPlan() {
	if m.plan == nil {
		return
	}
	res, err := setup.ExecutePlan(m.plan, m.cfg.DryRun)
	m.execResult = res
	if err != nil {
		m.execErr = err.Error()
	} else {
		m.execErr = ""
	}
	if !m.cfg.DryRun {
		rep, cErr := setup.CheckDocs(m.cfg.TargetDir, m.cfg.DocsSubdir)
		m.checkRep = rep
		if cErr != nil {
			m.checkErr = cErr.Error()
		} else {
			m.checkErr = ""
		}
	}
	m.step = StepDone
}

func (m Model) viewReview() string {
	var b strings.Builder
	b.WriteString(m.theme.title.Render("Step 5: 実行プラン確認 (まだファイルは変更されていません)"))
	b.WriteString("\n\n")

	if m.planErr != "" {
		b.WriteString(m.theme.err.Render("プラン構築エラー: " + m.planErr))
		b.WriteString("\n\n")
		b.WriteString(m.renderButton("← 戻る", true))
		return b.String()
	}

	c := m.plan.Counts
	summary := fmt.Sprintf(
		"対象: %s  |  Scale: %s\nCREATE: %d  •  SKIP: %d  •  BACKUP+WRITE: %d  •  OVERWRITE: %d  •  APPEND: %d",
		m.plan.Target.DocsDir,
		strings.ToUpper(string(m.plan.Config.Scale)),
		c.Create, c.Skip, c.BackupOverwrite, c.Overwrite, c.Append,
	)
	b.WriteString(summary + "\n")
	if c.Overwrite > 0 {
		b.WriteString(m.theme.err.Render("⚠ バックアップなしの上書きが含まれています。必要に応じて Esc で戻り、スキップまたは .bak 退避に変更してください。") + "\n")
	}
	b.WriteString("\n")

	win := m.reviewWindowSize()
	start := m.reviewScroll
	end := start + win
	if end > len(m.plan.Items) {
		end = len(m.plan.Items)
	}

	var list strings.Builder
	for i := start; i < end; i++ {
		it := m.plan.Items[i]
		list.WriteString(fmt.Sprintf("%s %-34s %s\n",
			m.renderActionBadge(it.Action),
			it.RelPath,
			m.theme.muted.Render(it.Reason),
		))
	}
	if len(m.plan.Items) > win {
		list.WriteString(m.theme.muted.Render(fmt.Sprintf("... (%d-%d / %d 件, ↑↓でスクロール)", start+1, end, len(m.plan.Items))))
	}
	b.WriteString(m.theme.card.Width(m.cardWidth()).Render(strings.TrimRight(list.String(), "\n")))
	b.WriteString("\n\n")

	execLabel := "セットアップを実行する"
	if m.cfg.DryRun {
		execLabel = "Dry-Run を実行する (変更なし)"
	}
	dryToggleLabel := "Dry-Run: OFF"
	if m.cfg.DryRun {
		dryToggleLabel = "Dry-Run: ON"
	}

	b.WriteString(strings.Join([]string{
		m.renderButton(execLabel, m.reviewFocus == 0),
		m.renderButton(dryToggleLabel, m.reviewFocus == 1),
		m.renderButton("← 戻る", m.reviewFocus == 2),
	}, "  "))
	b.WriteString("\n")
	b.WriteString(m.theme.footer.Render("↑↓: スクロール  •  ←→/Tab: ボタン選択  •  d: Dry-Run切替  •  y/Enter: 実行  •  Esc: 戻る"))
	return b.String()
}

// --- Step 6: Done & Post-Check ---

func (m Model) updateDone(msg tea.Msg) (tea.Model, tea.Cmd) {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch k.String() {
	case "q", "enter", "esc":
		return m, tea.Quit
	case "c":
		if !m.cfg.DryRun {
			m.runCheck(StepDone)
		}
	}
	return m, nil
}

func (m Model) viewDone() string {
	var b strings.Builder
	if m.cfg.DryRun {
		b.WriteString(m.theme.warn.Render("Step 6: Dry-Run 完了（ディスクへの書き込みは行っていません）"))
	} else {
		b.WriteString(m.theme.ok.Render("Step 6: セットアップ完了"))
	}
	b.WriteString("\n\n")

	if m.execErr != "" {
		b.WriteString(m.theme.err.Render("実行エラー: "+m.execErr) + "\n")
	}
	if m.execResult != nil {
		b.WriteString(fmt.Sprintf("成功/予定: %d  •  スキップ: %d  •  失敗: %d\n\n",
			m.execResult.Succeeded, m.execResult.Skipped, m.execResult.Failed))

		var backups []string
		var errs []string
		for _, it := range m.execResult.Items {
			if it.BackupPath != "" {
				backups = append(backups, it.BackupPath)
			}
			if it.Err != nil {
				errs = append(errs, fmt.Sprintf("%s: %v", it.Planned.RelPath, it.Err))
			}
		}
		if len(backups) > 0 {
			b.WriteString(m.theme.warn.Render("作成されたバックアップ:") + "\n")
			for _, bp := range backups {
				b.WriteString("  • " + bp + "\n")
			}
			b.WriteString("\n")
		}
		if len(errs) > 0 {
			b.WriteString(m.theme.err.Render("失敗した項目:") + "\n")
			for _, e := range errs {
				b.WriteString("  • " + e + "\n")
			}
			b.WriteString("\n")
		}
	}

	if !m.cfg.DryRun && m.checkErr == "" && m.checkRep.Exists {
		b.WriteString(m.theme.cardActive.Width(m.cardWidth()).Render(FormatCheckReport(m.checkRep)))
		b.WriteString("\n\n")
	}

	b.WriteString(m.renderButton("終了 (Enter / q)", true))
	if !m.cfg.DryRun {
		b.WriteString("  " + m.theme.muted.Render("(c: 診断詳細)"))
	}
	return b.String()
}

// --- Check View ---

func (m *Model) runCheck(returnTo Step) {
	m.syncConfigFromInputs()
	m.returnStep = returnTo
	rep, err := setup.CheckDocs(m.cfg.TargetDir, m.cfg.DocsSubdir)
	m.checkRep = rep
	if err != nil {
		m.checkErr = err.Error()
	} else {
		m.checkErr = ""
	}
	m.step = StepCheck
}

func (m Model) updateCheck(msg tea.Msg) (tea.Model, tea.Cmd) {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch k.String() {
	case "esc", "enter", "q":
		if m.returnStep == StepTarget {
			m.step = StepTarget
			m.targetFocus = 2
			m.syncTargetFocus()
			return m, nil
		}
		m.step = m.returnStep
		return m, nil
	}
	return m, nil
}

func (m Model) viewCheck() string {
	var b strings.Builder
	b.WriteString(m.theme.title.Render("既存ドキュメント診断 (CLAUDE.md / AGENTS.md / ADR_RULES 準拠チェック)"))
	b.WriteString("\n\n")

	if m.checkErr != "" {
		b.WriteString(m.theme.err.Render("診断エラー: " + m.checkErr))
	} else {
		b.WriteString(m.theme.card.Width(m.cardWidth()).Render(FormatCheckReport(m.checkRep)))
	}
	b.WriteString("\n\n")
	b.WriteString(m.renderButton("← 戻る (Enter / Esc)", true))
	return b.String()
}

// FormatCheckReport formats a CheckReport into a concise human-readable summary.
func FormatCheckReport(r setup.CheckReport) string {
	if !r.Exists {
		return fmt.Sprintf("docs ディレクトリが見つかりません: %s", r.DocsDir)
	}
	var b strings.Builder
	b.WriteString(fmt.Sprintf("対象: %s\n", r.DocsDir))
	b.WriteString(fmt.Sprintf("推定スケール: %s  |  ADR数: %d  |  残存 TODO 合計: %d\n",
		strings.ToUpper(string(r.DetectedScale)), len(r.ADRFiles), r.TotalTodos))

	if len(r.MissingRequiredFiles) == 0 {
		b.WriteString("✓ 必須ファイル: すべて揃っています\n")
	} else {
		b.WriteString("✗ 不足ファイル: " + strings.Join(r.MissingRequiredFiles, ", ") + "\n")
	}

	if r.ImplementationWarning {
		b.WriteString(fmt.Sprintf("! implementation.md が %d 行あります（詳細は specs/ へ分離推奨）\n", r.ImplementationLines))
	} else {
		b.WriteString("✓ implementation.md: 入口専用を維持\n")
	}

	if len(r.IndexIssues) == 0 {
		b.WriteString("✓ ADR_INDEX.md 整合性: 問題なし\n")
	} else {
		b.WriteString("✗ ADR_INDEX.md 不整合:\n")
		for _, issue := range r.IndexIssues {
			b.WriteString("  - " + issue + "\n")
		}
	}

	if len(r.TodoCounts) > 0 {
		b.WriteString("残存 TODO の多い上位ファイル:\n")
		limit := len(r.TodoCounts)
		if limit > 6 {
			limit = 6
		}
		for i := 0; i < limit; i++ {
			b.WriteString(fmt.Sprintf("  - %-28s %d 件\n", r.TodoCounts[i].RelPath, r.TodoCounts[i].Count))
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

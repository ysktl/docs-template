package tui

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/ysktl/docs-template/internal/setup"
)

// Step identifies the active screen in the sequential setup wizard.
type Step int

const (
	StepTarget Step = iota
	StepScale
	StepProject
	StepOptions
	StepReview
	StepDone
	StepCheck
)

type stepMeta struct {
	step  Step
	label string
}

var wizardSteps = []stepMeta{
	{StepTarget, "1.対象"},
	{StepScale, "2.規模"},
	{StepProject, "3.概要"},
	{StepOptions, "4.設定"},
	{StepReview, "5.確認"},
	{StepDone, "6.完了"},
}

// Model is the Bubble Tea model for the interactive docs setup wizard.
type Model struct {
	fsys   fs.FS
	theme  theme
	width  int
	height int

	step       Step
	returnStep Step
	cfg        setup.SetupConfig
	targetInfo setup.TargetInfo
	inspectErr string

	// Step 1: Target inputs
	targetInput textinput.Model
	subdirInput textinput.Model
	targetFocus int // 0=target dir, 1=docs subdir, 2=next btn, 3=check existing docs btn

	// Step 2: Scale diagnostic & override
	assessment     setup.ScaleAssessment
	scaleManual    bool
	scaleFocus     int // 0..3 questions, 4 scale selector, 5 next btn
	scaleCursorIdx int // 0=small, 1=middle, 2=large

	// Step 3: Project info
	projectNameInput    textinput.Model
	projectSummaryInput textinput.Model
	projectFocus        int // 0=name, 1=summary, 2=next btn

	// Step 4: ADR, CLAUDE.md / AGENTS.md, Conflict policy
	adrTitleInput textinput.Model
	adrSlugInput  textinput.Model
	optionsFocus  int // 0=toggle ADR, 1=ADR title, 2=ADR slug, 3=ADR status, 4=CLAUDE.md, 5=AGENTS.md, 6=conflict, 7=next

	// Step 5: Plan review
	plan         *setup.SetupPlan
	planErr      string
	reviewScroll int
	reviewFocus  int // 0=execute/dry-run btn, 1=toggle dry-run btn, 2=back btn

	// Step 6: Execution & Check
	execResult *setup.ExecutionResult
	execErr    string
	checkRep   setup.CheckReport
	checkErr   string
}

// NewModel creates a new setup wizard starting at StepTarget.
func NewModel(fsys fs.FS, initialTarget string, dryRun bool) Model {
	resolved, _ := setup.ResolvePath(initialTarget)
	cfg := setup.DefaultConfig(resolved)
	cfg.DryRun = dryRun

	targetIn := textinput.New()
	targetIn.Placeholder = "/path/to/your-repo"
	targetIn.SetValue(resolved)
	targetIn.Focus()
	targetIn.Width = 58

	subdirIn := textinput.New()
	subdirIn.Placeholder = "docs"
	subdirIn.SetValue(cfg.DocsSubdir)
	subdirIn.Width = 24

	projNameIn := textinput.New()
	projNameIn.Placeholder = "my-service"
	projNameIn.Width = 44

	projSumIn := textinput.New()
	projSumIn.Placeholder = "例: 注文と請求を管理するバックエンド API（空欄可）"
	projSumIn.Width = 64

	adrTitleIn := textinput.New()
	adrTitleIn.Placeholder = "Initial Architecture"
	adrTitleIn.SetValue("Initial Architecture")
	adrTitleIn.Width = 48

	adrSlugIn := textinput.New()
	adrSlugIn.Placeholder = "initial-architecture（空欄時はタイトルから自動生成）"
	adrSlugIn.Width = 48

	m := Model{
		fsys:                fsys,
		theme:               defaultTheme(),
		width:               96,
		height:              30,
		step:                StepTarget,
		cfg:                 cfg,
		targetInput:         targetIn,
		subdirInput:         subdirIn,
		projectNameInput:    projNameIn,
		projectSummaryInput: projSumIn,
		adrTitleInput:       adrTitleIn,
		adrSlugInput:        adrSlugIn,
	}
	m.refreshTargetInfo()
	return m
}

func (m Model) Init() tea.Cmd {
	return textinput.Blink
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
	}

	switch m.step {
	case StepTarget:
		return m.updateTarget(msg)
	case StepScale:
		return m.updateScale(msg)
	case StepProject:
		return m.updateProject(msg)
	case StepOptions:
		return m.updateOptions(msg)
	case StepReview:
		return m.updateReview(msg)
	case StepDone:
		return m.updateDone(msg)
	case StepCheck:
		return m.updateCheck(msg)
	default:
		return m, nil
	}
}

func (m Model) View() string {
	var b strings.Builder
	b.WriteString(m.renderHeader())
	b.WriteString("\n\n")

	switch m.step {
	case StepTarget:
		b.WriteString(m.viewTarget())
	case StepScale:
		b.WriteString(m.viewScale())
	case StepProject:
		b.WriteString(m.viewProject())
	case StepOptions:
		b.WriteString(m.viewOptions())
	case StepReview:
		b.WriteString(m.viewReview())
	case StepDone:
		b.WriteString(m.viewDone())
	case StepCheck:
		b.WriteString(m.viewCheck())
	}

	return lipgloss.NewStyle().Padding(1, 2).Render(b.String())
}

func (m Model) renderHeader() string {
	title := m.theme.header.Render(" docs-template Setup Wizard ")
	sub := m.theme.subHeader.Render(" 安全・順番に設計文書と AI ルールを初期化")
	if m.cfg.DryRun {
		sub += "  " + m.theme.warn.Render("[DRY-RUN]")
	}

	if m.step == StepCheck {
		return title + sub + "\n" + m.theme.stepActive.Render("既存ドキュメント診断 (Check)")
	}

	parts := make([]string, 0, len(wizardSteps))
	for _, s := range wizardSteps {
		switch {
		case s.step == m.step:
			parts = append(parts, m.theme.stepActive.Render(s.label))
		case s.step < m.step:
			parts = append(parts, m.theme.stepDone.Render("✓ "+s.label))
		default:
			parts = append(parts, m.theme.stepPending.Render(s.label))
		}
	}
	return title + sub + "\n" + strings.Join(parts, m.theme.muted.Render(" › "))
}

func (m *Model) refreshTargetInfo() {
	m.cfg.TargetDir = strings.TrimSpace(m.targetInput.Value())
	subdir := strings.Trim(strings.TrimSpace(m.subdirInput.Value()), "/")
	if subdir == "" {
		subdir = "docs"
	}
	m.cfg.DocsSubdir = subdir

	info, err := setup.InspectTarget(m.cfg.TargetDir, m.cfg.DocsSubdir)
	if err != nil {
		m.inspectErr = err.Error()
		m.targetInfo = setup.TargetInfo{}
		return
	}
	m.inspectErr = ""
	m.targetInfo = info

	// Pre-fill ProjectName from target basename if untouched.
	if strings.TrimSpace(m.projectNameInput.Value()) == "" && info.ResolvedDir != "" {
		base := filepath.Base(info.ResolvedDir)
		if base != "" && base != "." && base != string(filepath.Separator) {
			m.projectNameInput.SetValue(base)
		}
	}
}

func (m *Model) buildReviewPlan() {
	m.syncConfigFromInputs()
	plan, err := setup.BuildPlan(m.fsys, m.cfg, time.Now())
	if err != nil {
		m.plan = nil
		m.planErr = err.Error()
		return
	}
	m.plan = plan
	m.planErr = ""
	m.reviewScroll = 0
}

func (m *Model) syncConfigFromInputs() {
	m.cfg.TargetDir = strings.TrimSpace(m.targetInput.Value())
	subdir := strings.Trim(strings.TrimSpace(m.subdirInput.Value()), "/")
	if subdir == "" {
		subdir = "docs"
	}
	m.cfg.DocsSubdir = subdir
	m.cfg.ProjectName = strings.TrimSpace(m.projectNameInput.Value())
	m.cfg.ProjectSummary = strings.TrimSpace(m.projectSummaryInput.Value())
	m.cfg.ADRTitle = strings.TrimSpace(m.adrTitleInput.Value())
	m.cfg.ADRSlug = strings.TrimSpace(m.adrSlugInput.Value())
}

func (m Model) cardWidth() int {
	w := m.width - 6
	if w < 60 {
		return 60
	}
	if w > 104 {
		return 104
	}
	return w
}

func (m Model) renderButton(label string, focused bool) string {
	if focused {
		return m.theme.buttonFocus.Render(label)
	}
	return m.theme.button.Render(label)
}

func (m Model) renderActionBadge(a setup.FileAction) string {
	switch a {
	case setup.ActionCreate:
		return m.theme.badgeCreate.Render(fmt.Sprintf("[%-12s]", a))
	case setup.ActionSkip:
		return m.theme.badgeSkip.Render(fmt.Sprintf("[%-12s]", a))
	case setup.ActionBackupOverwrite:
		return m.theme.badgeBackup.Render(fmt.Sprintf("[%-12s]", a))
	case setup.ActionOverwrite:
		return m.theme.badgeOver.Render(fmt.Sprintf("[%-12s]", a))
	case setup.ActionAppend:
		return m.theme.badgeAppend.Render(fmt.Sprintf("[%-12s]", a))
	default:
		return fmt.Sprintf("[%-12s]", a)
	}
}

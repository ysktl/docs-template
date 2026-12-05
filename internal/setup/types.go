package setup

import "time"

// Scale represents the project documentation scale defined in SCALE_GUIDE.md.
type Scale string

const (
	ScaleSmall  Scale = "small"
	ScaleMiddle Scale = "middle"
	ScaleLarge  Scale = "large"
)

// ConflictPolicy defines how existing destination files are handled.
type ConflictPolicy string

const (
	ConflictSkip      ConflictPolicy = "skip"
	ConflictBackup    ConflictPolicy = "backup"
	ConflictOverwrite ConflictPolicy = "overwrite"
)

// InstructionPlacement defines where and how an AI instruction file is installed.
type InstructionPlacement string

const (
	PlacementInDocs InstructionPlacement = "docs"
	PlacementInRoot InstructionPlacement = "root"
	PlacementSkip   InstructionPlacement = "skip"
)

// ClaudePlacement defines where and how CLAUDE.md instructions are installed.
type ClaudePlacement = InstructionPlacement

const (
	ClaudeInDocs ClaudePlacement = PlacementInDocs
	ClaudeInRoot ClaudePlacement = PlacementInRoot
	ClaudeSkip   ClaudePlacement = PlacementSkip
)

// AgentsPlacement defines where and how AGENTS.md instructions are installed.
type AgentsPlacement = InstructionPlacement

const (
	AgentsInDocs AgentsPlacement = PlacementInDocs
	AgentsInRoot AgentsPlacement = PlacementInRoot
	AgentsSkip   AgentsPlacement = PlacementSkip
)

// FileAction describes the planned operation for a single file.
type FileAction string

const (
	ActionCreate          FileAction = "CREATE"
	ActionSkip            FileAction = "SKIP"
	ActionBackupOverwrite FileAction = "BACKUP+WRITE"
	ActionOverwrite       FileAction = "OVERWRITE"
	ActionAppend          FileAction = "APPEND"
)

// ScaleAssessment holds answers to the SCALE_GUIDE diagnostic questions.
type ScaleAssessment struct {
	MultiModuleOrMaintainer  bool
	ExternalOrPersistence    bool
	MultiEnvOrTeam           bool
	HighAvailabilitySecurity bool
}

// ScaleInfo describes a scale's characteristics and included document files.
type ScaleInfo struct {
	Scale     Scale
	Label     string
	Summary   string
	WhenToUse string
	CoreDocs  []string
}

// SetupConfig captures all user choices collected across the setup wizard.
type SetupConfig struct {
	TargetDir        string
	DocsSubdir       string
	Scale            Scale
	ProjectName      string
	ProjectSummary   string
	CreateInitialADR bool
	ADRTitle         string
	ADRSlug          string
	ADRStatus        string
	ADRContext       string
	ADRDecision      string
	ClaudePlacement  ClaudePlacement
	AgentsPlacement  AgentsPlacement
	ConflictPolicy   ConflictPolicy
	DryRun           bool
}

// DefaultConfig returns a safe default configuration for the given target directory.
func DefaultConfig(targetDir string) SetupConfig {
	return SetupConfig{
		TargetDir:       targetDir,
		DocsSubdir:      "docs",
		Scale:           ScaleSmall,
		ADRStatus:       "Proposed",
		ClaudePlacement: ClaudeInDocs,
		AgentsPlacement: AgentsInDocs,
		ConflictPolicy:  ConflictSkip,
	}
}

// TargetInfo summarizes the current state of the target repository before setup.
type TargetInfo struct {
	ResolvedDir      string
	Exists           bool
	IsDir            bool
	IsGitRepo        bool
	GitBranch        string
	DocsDir          string
	DocsExists       bool
	ExistingDocs     []string
	DetectedScale    Scale
	RootClaudeExists bool
	DocsClaudeExists bool
	RootAgentsExists bool
	DocsAgentsExists bool
}

// PlannedFile represents a single file operation in the setup plan.
type PlannedFile struct {
	RelPath        string
	DestPath       string
	Action         FileAction
	Reason         string
	Content        string
	ExistingExists bool
}

// PlanCounts aggregates planned actions by type.
type PlanCounts struct {
	Create          int
	Skip            int
	BackupOverwrite int
	Overwrite       int
	Append          int
}

// SetupPlan is the complete, deterministic list of operations to perform.
type SetupPlan struct {
	Config      SetupConfig
	Target      TargetInfo
	GeneratedAt time.Time
	Items       []PlannedFile
	Counts      PlanCounts
}

// ExecutedItem records the outcome of executing one PlannedFile.
type ExecutedItem struct {
	Planned    PlannedFile
	BackupPath string
	Applied    bool
	Err        error
}

// ExecutionResult holds the result of applying a SetupPlan.
type ExecutionResult struct {
	DryRun    bool
	Items     []ExecutedItem
	Succeeded int
	Skipped   int
	Failed    int
}

// TodoCount reports remaining TODO markers in a single document.
type TodoCount struct {
	RelPath string
	Count   int
}

// CheckReport summarizes health and rule compliance for an installed docs/ directory.
type CheckReport struct {
	DocsDir               string
	Exists                bool
	DetectedScale         Scale
	MissingRequiredFiles  []string
	ImplementationLines   int
	ImplementationWarning bool
	ADRFiles              []string
	IndexIssues           []string
	TodoCounts            []TodoCount
	TotalTodos            int
}

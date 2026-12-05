# Project Documentation Templates

> English | [日本語](README_JP.md)

A collection of architecture, requirements, and design documentation templates tailored to project scale.
Copy the template directory for your chosen scale into `docs/` in your target repository, or initialize it safely with the interactive setup TUI.

## Usage

### 1. Interactive Setup TUI (Recommended)

Handle scale assessment, initial project metadata, safe `CLAUDE.md` / `AGENTS.md` (Antigravity CLI) integration, and file conflict protection step by step—avoiding extra AI round-trips and token overhead. Templates are embedded in the binary, so you can run it against any repository.

```bash
# Run the interactive setup wizard directly
go run ./cmd/docs-setup --target /path/to/your-repo

# Preview the file plan without modifying anything (Dry-Run)
go run ./cmd/docs-setup --target /path/to/your-repo --dry-run

# Validate an existing docs/ directory (structure, ADR_INDEX consistency, remaining TODOs)
go run ./cmd/docs-setup check --target /path/to/your-repo
```

### 2. Manual Copy

1. Choose a project scale in [SCALE_GUIDE.md](SCALE_GUIDE.md).
2. Copy one of `small/`, `middle/`, or `large/` into `<repository>/docs/`.
3. Fill in the `<!-- TODO -->` placeholders in each file.
4. Add ADRs under `docs/adr/` and keep the index updated according to [ADR_RULES.md](ADR_RULES.md).

Example directory layout after setup:

```text
<repository>/docs/
├── README.md
├── requirements.md
├── usecases.md
├── architecture.md
├── constraints.md
├── implementation.md
├── specs/
│   ├── README.md
│   └── implementation.md
└── adr/
    ├── README.md
    ├── ADR_RULES.md
    ├── ADR_INDEX.md
    └── ADR_TEMPLATE.md
```

The `README.md` inside the template documents how to read and maintain the documentation for the target project.

## Document Responsibilities

| Document | What to include | What to exclude |
| --- | --- | --- |
| Requirements | What is needed and acceptance criteria | Implementation steps or specific tech choices |
| Use cases | Who does what, under which conditions | Class design or database schema |
| Architecture | System boundaries, modules, and integrations | Work tasks or progress tracking |
| Constraints | Rules, non-functional requirements, exceptions | Step-by-step procedures to satisfy constraints |
| Implementation | Implementation details, layout, procedures, verification | Rationale for key decisions (record in ADRs) |
| ADR | Significant architectural decisions and their rationale | Migration plans, progress, or task tables |

## ADR

See [ADR_RULES.md](ADR_RULES.md) for shared ADR conventions and [ADR.md](ADR.md) for the base format.
Each scale includes self-contained `adr/` operational files (`README.md`, `ADR_RULES.md`, `ADR_INDEX.md`, `ADR_TEMPLATE.md`) so the copied `docs/` directory works standalone.

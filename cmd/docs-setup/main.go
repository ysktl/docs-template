package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	docstemplate "github.com/ysktl/docs-template"
	"github.com/ysktl/docs-template/internal/setup"
	"github.com/ysktl/docs-template/internal/tui"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "check" {
		runCheckCLI(os.Args[2:])
		return
	}

	var (
		targetDir string
		dryRun    bool
	)
	fs := flag.NewFlagSet("docs-setup", flag.ExitOnError)
	fs.StringVar(&targetDir, "target", ".", "target repository directory")
	fs.BoolVar(&dryRun, "dry-run", false, "preview changes without writing files")
	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage:\n  docs-setup [--target <dir>] [--dry-run]\n  docs-setup check [--target <dir>] [--subdir docs]\n\nFlags:\n")
		fs.PrintDefaults()
	}
	_ = fs.Parse(os.Args[1:])

	m := tui.NewModel(docstemplate.EmbeddedTemplates, targetDir, dryRun)
	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func runCheckCLI(args []string) {
	var (
		targetDir string
		subdir    string
	)
	fs := flag.NewFlagSet("docs-setup check", flag.ExitOnError)
	fs.StringVar(&targetDir, "target", ".", "target repository directory")
	fs.StringVar(&subdir, "subdir", "docs", "docs directory name inside target repository")
	_ = fs.Parse(args)

	rep, err := setup.CheckDocs(targetDir, subdir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "check error: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(tui.FormatCheckReport(rep))
	if !rep.Exists || len(rep.MissingRequiredFiles) > 0 || len(rep.IndexIssues) > 0 {
		os.Exit(1)
	}
}

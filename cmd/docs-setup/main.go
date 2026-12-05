package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	docstemplate "github.com/ysktl/docs-template"
	"github.com/ysktl/docs-template/internal/setup"
	"github.com/ysktl/docs-template/internal/tui"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, runInteractive))
}

type interactiveRunner func(targetDir string, dryRun bool) error

func runInteractive(targetDir string, dryRun bool) error {
	m := tui.NewModel(docstemplate.EmbeddedTemplates, targetDir, dryRun)
	p := tea.NewProgram(m, tea.WithAltScreen())
	_, err := p.Run()
	return err
}

func run(args []string, stdout, stderr io.Writer, startTUI interactiveRunner) int {
	if len(args) > 0 && args[0] == "check" {
		return runCheckCLI(args[1:], stdout, stderr)
	}

	var (
		targetDir string
		dryRun    bool
	)
	fs := flag.NewFlagSet("docs-setup", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&targetDir, "target", ".", "target repository directory")
	fs.BoolVar(&dryRun, "dry-run", false, "preview changes without writing files")
	fs.Usage = func() {
		fmt.Fprintf(stderr, "Usage:\n  docs-setup [--target <dir>] [--dry-run]\n  docs-setup check [--target <dir>] [--subdir docs]\n\nFlags:\n")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}

	if err := startTUI(targetDir, dryRun); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	return 0
}

func runCheckCLI(args []string, stdout, stderr io.Writer) int {
	var (
		targetDir string
		subdir    string
	)
	fs := flag.NewFlagSet("docs-setup check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&targetDir, "target", ".", "target repository directory")
	fs.StringVar(&subdir, "subdir", "docs", "docs directory name inside target repository")
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}

	rep, err := setup.CheckDocs(targetDir, subdir)
	if err != nil {
		fmt.Fprintf(stderr, "check error: %v\n", err)
		return 1
	}
	fmt.Fprintln(stdout, tui.FormatCheckReport(rep))
	if !rep.Exists || len(rep.MissingRequiredFiles) > 0 || len(rep.IndexIssues) > 0 {
		return 1
	}
	return 0
}

package tui

import "github.com/charmbracelet/lipgloss"

type theme struct {
	header      lipgloss.Style
	subHeader   lipgloss.Style
	stepActive  lipgloss.Style
	stepDone    lipgloss.Style
	stepPending lipgloss.Style
	card        lipgloss.Style
	cardActive  lipgloss.Style
	title       lipgloss.Style
	label       lipgloss.Style
	muted       lipgloss.Style
	ok          lipgloss.Style
	warn        lipgloss.Style
	err         lipgloss.Style
	accent      lipgloss.Style
	badgeCreate lipgloss.Style
	badgeSkip   lipgloss.Style
	badgeBackup lipgloss.Style
	badgeOver   lipgloss.Style
	badgeAppend lipgloss.Style
	button      lipgloss.Style
	buttonFocus lipgloss.Style
	footer      lipgloss.Style
}

func defaultTheme() theme {
	return theme{
		header: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("230")).
			Background(lipgloss.Color("62")).
			Padding(0, 1),
		subHeader: lipgloss.NewStyle().
			Foreground(lipgloss.Color("245")),
		stepActive: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("229")).
			Background(lipgloss.Color("63")).
			Padding(0, 1),
		stepDone: lipgloss.NewStyle().
			Foreground(lipgloss.Color("42")).
			Padding(0, 1),
		stepPending: lipgloss.NewStyle().
			Foreground(lipgloss.Color("242")).
			Padding(0, 1),
		card: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("238")).
			Padding(0, 1),
		cardActive: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("63")).
			Padding(0, 1),
		title: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("111")),
		label: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("252")),
		muted: lipgloss.NewStyle().
			Foreground(lipgloss.Color("244")),
		ok: lipgloss.NewStyle().
			Foreground(lipgloss.Color("42")).
			Bold(true),
		warn: lipgloss.NewStyle().
			Foreground(lipgloss.Color("214")).
			Bold(true),
		err: lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Bold(true),
		accent: lipgloss.NewStyle().
			Foreground(lipgloss.Color("81")).
			Bold(true),
		badgeCreate: lipgloss.NewStyle().
			Foreground(lipgloss.Color("42")).
			Bold(true),
		badgeSkip: lipgloss.NewStyle().
			Foreground(lipgloss.Color("244")),
		badgeBackup: lipgloss.NewStyle().
			Foreground(lipgloss.Color("214")).
			Bold(true),
		badgeOver: lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Bold(true),
		badgeAppend: lipgloss.NewStyle().
			Foreground(lipgloss.Color("81")).
			Bold(true),
		button: lipgloss.NewStyle().
			Foreground(lipgloss.Color("250")).
			Background(lipgloss.Color("237")).
			Padding(0, 2),
		buttonFocus: lipgloss.NewStyle().
			Foreground(lipgloss.Color("230")).
			Background(lipgloss.Color("63")).
			Bold(true).
			Padding(0, 2),
		footer: lipgloss.NewStyle().
			Foreground(lipgloss.Color("244")).
			MarginTop(1),
	}
}

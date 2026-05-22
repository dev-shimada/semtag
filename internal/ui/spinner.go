package ui

import (
	"fmt"
	"os"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	spinnerSty = lipgloss.NewStyle().Foreground(lipgloss.Color("39"))
	checkSty   = lipgloss.NewStyle().Foreground(lipgloss.Color("82")).Bold(true)
	errorSty   = lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Bold(true)
)

type doneMsg struct{ err error }

type spinnerModel struct {
	spinner spinner.Model
	label   string
	fn      func() error
	done    bool
	err     error
}

func (m spinnerModel) Init() tea.Cmd {
	return tea.Batch(
		m.spinner.Tick,
		func() tea.Msg { return doneMsg{err: m.fn()} },
	)
}

func (m spinnerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case doneMsg:
		m.done = true
		m.err = msg.err
		return m, tea.Quit
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			m.err = fmt.Errorf("interrupted")
			m.done = true
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m spinnerModel) View() string {
	if m.done {
		if m.err != nil {
			return errorSty.Render("✗") + " " + m.label + "\n"
		}
		return checkSty.Render("✓") + " " + m.label + "\n"
	}
	return spinnerSty.Render(m.spinner.View()) + " " + m.label + "\n"
}

func RunWithSpinner(label string, fn func() error) error {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = spinnerSty

	m := spinnerModel{spinner: s, label: label, fn: fn}
	prog := tea.NewProgram(m, tea.WithInput(nil))
	result, err := prog.Run()
	if err != nil {
		// Fallback for non-TTY environments
		if execErr := fn(); execErr != nil {
			fmt.Fprintf(os.Stderr, "%s %s\n", errorSty.Render("✗"), label)
			return execErr
		}
		fmt.Fprintf(os.Stdout, "%s %s\n", checkSty.Render("✓"), label)
		return nil
	}
	return result.(spinnerModel).err
}

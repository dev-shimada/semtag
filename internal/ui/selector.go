package ui

import (
	"fmt"
	"io"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var ErrCancelled = fmt.Errorf("selection cancelled")

var (
	titleStyle      = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39")).MarginLeft(2)
	selectedNameSty = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))
	normalNameSty   = lipgloss.NewStyle().Foreground(lipgloss.Color("255"))
	versionSty      = lipgloss.NewStyle().Foreground(lipgloss.Color("82"))
	dimSty          = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
)

type VersionItem struct {
	Label   string
	Version string
}

type versionListItem struct {
	idx  int
	item VersionItem
}

func (v versionListItem) FilterValue() string { return v.item.Label + " " + v.item.Version }

type versionDelegate struct{}

func (d versionDelegate) Height() int                               { return 1 }
func (d versionDelegate) Spacing() int                              { return 0 }
func (d versionDelegate) Update(msg tea.Msg, m *list.Model) tea.Cmd { return nil }

func (d versionDelegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	v, ok := item.(versionListItem)
	if !ok {
		return
	}

	isSelected := index == m.Index()

	cursor := "  "
	if isSelected {
		cursor = "▸ "
	}

	label := fmt.Sprintf("%-10s", v.item.Label)
	var labelStr string
	if isSelected {
		labelStr = selectedNameSty.Render(label)
	} else {
		labelStr = normalNameSty.Render(label)
	}

	ver := versionSty.Render(v.item.Version)

	_, _ = fmt.Fprintf(w, "%s%s %s", cursor, labelStr, ver)
}

type selectModel struct {
	list      list.Model
	selected  int
	cancelled bool
}

func (m selectModel) Init() tea.Cmd { return nil }

func (m selectModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.Type == tea.KeyCtrlC || msg.String() == "q" {
			m.cancelled = true
			return m, tea.Quit
		}
		if msg.Type == tea.KeyEnter {
			if item, ok := m.list.SelectedItem().(versionListItem); ok {
				m.selected = item.idx
				return m, tea.Quit
			}
		}
	case tea.WindowSizeMsg:
		logoHeight := len(logoLines) + 1
		h := msg.Height - logoHeight - 4
		if h < 5 {
			h = 5
		}
		if h > 20 {
			h = 20
		}
		m.list.SetWidth(msg.Width)
		m.list.SetHeight(h)
		return m, nil
	}
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m selectModel) View() string {
	return LogoString() + m.list.View()
}

func SelectVersion(label string, items []VersionItem) (int, error) {
	listItems := make([]list.Item, len(items))
	for i, item := range items {
		listItems[i] = versionListItem{idx: i, item: item}
	}

	d := versionDelegate{}
	logoHeight := len(logoLines) + 1
	height := len(items) + 6
	if height > 20 {
		height = 20
	}
	l := list.New(listItems, d, 60, height-logoHeight)
	l.Title = label
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(false)
	l.Styles.Title = titleStyle

	m := selectModel{list: l, selected: -1}
	prog := tea.NewProgram(m, tea.WithAltScreen())
	result, err := prog.Run()
	if err != nil {
		return 0, fmt.Errorf("selector error: %w", err)
	}

	final := result.(selectModel)
	if final.cancelled || final.selected < 0 {
		return 0, ErrCancelled
	}
	return final.selected, nil
}

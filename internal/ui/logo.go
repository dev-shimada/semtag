package ui

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

var logoLines = []string{
	` ███████╗ ███████╗ ███╗   ███╗ ████████╗  █████╗   ██████╗ `,
	` ██╔════╝ ██╔════╝ ████╗ ████║ ╚══██╔══╝ ██╔══██╗ ██╔════╝ `,
	` ███████╗ █████╗   ██╔████╔██║    ██║    ███████║ ██║  ███╗`,
	` ╚════██║ ██╔══╝   ██║╚██╔╝██║    ██║    ██╔══██║ ██║   ██║`,
	` ███████║ ███████╗ ██║ ╚═╝ ██║    ██║    ██║  ██║ ╚██████╔╝`,
	` ╚══════╝ ╚══════╝ ╚═╝     ╚═╝    ╚═╝    ╚═╝  ╚═╝  ╚═════╝ `,
}

var gradientColors = []lipgloss.Color{
	"#36D399",
	"#2EC4B6",
	"#26B5D3",
	"#1EA6F0",
	"#3B82F6",
	"#6366F1",
}

func LogoString() string {
	lines := make([]string, len(logoLines))
	for i, line := range logoLines {
		color := gradientColors[i%len(gradientColors)]
		lines[i] = lipgloss.NewStyle().Foreground(color).Render(line)
	}
	return fmt.Sprintf("%s\n", lipgloss.JoinVertical(lipgloss.Left, lines...))
}

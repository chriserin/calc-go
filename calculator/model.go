package calculator

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type Model struct {
	prompt  string
	input   string
	history []string
}

func New() Model {
	return Model{
		prompt: ">",
		input:  "",
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "enter":
			// Move current line to history
			m.history = append(m.history, m.prompt+" "+m.input)
			m.input = ""
			return m, nil
		default:
			// Accept numeric input
			if len(msg.String()) == 1 {
				char := msg.String()
				if isNumeric(char) {
					m.input += char
				}
			}
		}
	}

	return m, nil
}

func (m Model) View() string {
	var output strings.Builder

	// Show history
	for _, line := range m.history {
		output.WriteString(line + "\n")
	}

	// Show current prompt and input
	output.WriteString(m.prompt + " " + m.input)

	return output.String()
}

func isNumeric(s string) bool {
	return len(s) == 1 && s[0] >= '0' && s[0] <= '9'
}

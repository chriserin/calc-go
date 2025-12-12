package calculator

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type state int

const (
	stateWaitingFirstValue state = iota
	stateWaitingOperator
	stateWaitingSecondValue
)

type Model struct {
	prompt     string
	input      string
	history    []string
	currentState state
	firstValue string
	operator   string
}

func New() Model {
	return Model{
		prompt:       ">",
		input:        "",
		currentState: stateWaitingFirstValue,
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
			if m.currentState == stateWaitingFirstValue && m.input != "" {
				// Move to waiting for operator
				m.history = append(m.history, m.prompt+" "+m.input)
				m.firstValue = m.input
				m.input = ""
				m.currentState = stateWaitingOperator
			}
			return m, nil
		default:
			if len(msg.String()) == 1 {
				char := msg.String()

				if m.currentState == stateWaitingFirstValue {
					// Accept numeric input
					if isNumeric(char) {
						m.input += char
					}
				} else if m.currentState == stateWaitingOperator {
					// Accept operator
					if isOperator(char) {
						m.operator = char
						m.prompt = char
						m.currentState = stateWaitingSecondValue
					}
				} else if m.currentState == stateWaitingSecondValue {
					// Accept numeric input for second value
					if isNumeric(char) {
						m.input += char
					}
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

func isOperator(s string) bool {
	return s == "+" || s == "-" || s == "*" || s == "/"
}

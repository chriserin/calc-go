package calculator

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type state int

const (
	stateWaitingFirstValue state = iota
	stateWaitingOperator
	stateWaitingSecondValue
)

type clearInvalidIndicatorMsg struct{}

var (
	promptStyle       = lipgloss.NewStyle()
	blurredPromptStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
)

type Model struct {
	prompt               string
	input                string
	history              []string
	currentState         state
	firstValue           string
	operator             string
	lastResult           string
	showInvalidIndicator bool
	showError            bool
	focused              bool
}

func New() Model {
	return Model{
		prompt:       ">",
		input:        "",
		currentState: stateWaitingFirstValue,
		focused:      true,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.FocusMsg:
		m.focused = true
		return m, nil
	case tea.BlurMsg:
		m.focused = false
		return m, nil
	case clearInvalidIndicatorMsg:
		m.showInvalidIndicator = false
		return m, nil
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
			} else if m.currentState == stateWaitingSecondValue && m.input != "" {
				// Check for division by zero
				if (m.operator == "/" || m.operator == "//") && m.input == "0" {
					// Show error and stay in current state
					m.showError = true
					m.input = ""
					return m, nil
				}

				// Calculate result
				result := m.calculate()
				m.history = append(m.history, m.prompt+" "+m.input)
				m.history = append(m.history, "= "+result)

				// Reset for next calculation
				m.prompt = ">"
				m.input = ""
				m.firstValue = ""
				m.operator = ""
				m.lastResult = result
				m.currentState = stateWaitingFirstValue
			}
			return m, nil
		default:
			if len(msg.String()) == 1 {
				char := msg.String()

				if m.currentState == stateWaitingFirstValue {
					// Clear invalid indicator on any valid input
					if m.showInvalidIndicator && (isNumeric(char) || isOperator(char) || isDecimalPoint(char)) {
						m.showInvalidIndicator = false
					}

					// Check if minus entered as first character (negative number)
					if char == "-" && m.input == "" {
						// Accept minus as first character for negative number
						m.input += char
					} else if isOperator(char) && m.input != "" {
						// Check if operator entered with input (auto-submit value)
						// Move current input to history and transition to operator state
						m.history = append(m.history, m.prompt+" "+m.input)
						m.firstValue = m.input
						m.input = ""
						m.operator = char
						m.prompt = char
						m.currentState = stateWaitingSecondValue
					} else if isOperator(char) && m.input == "" && m.lastResult != "" {
						// Check if operator entered with lastResult available (chain calculation)
						m.firstValue = m.lastResult
						m.operator = char
						m.prompt = char
						m.currentState = stateWaitingSecondValue
					} else if isNumeric(char) {
						// Accept numeric input
						m.input += char
					} else if isDecimalPoint(char) && canAcceptDecimalPoint(m.input) {
						// Accept decimal point if not already present
						m.input += char
					} else if isDecimalPoint(char) && !canAcceptDecimalPoint(m.input) {
						// Second decimal point - show invalid indicator
						m.showInvalidIndicator = true
						return m, clearInvalidIndicatorAfter(2 * time.Second)
					} else {
						// Invalid character - show indicator
						m.showInvalidIndicator = true
						return m, clearInvalidIndicatorAfter(2 * time.Second)
					}
				} else if m.currentState == stateWaitingOperator {
					// Clear invalid indicator on valid input
					if m.showInvalidIndicator && isOperator(char) {
						m.showInvalidIndicator = false
					}

					// Accept operator
					if isOperator(char) {
						m.operator = char
						m.prompt = char
						m.currentState = stateWaitingSecondValue
					} else {
						// Invalid character - show indicator
						m.showInvalidIndicator = true
						return m, clearInvalidIndicatorAfter(2 * time.Second)
					}
				} else if m.currentState == stateWaitingSecondValue {
					// Clear error on valid input
					if m.showError && (isNumeric(char) || isDecimalPoint(char)) {
						m.showError = false
					}

					// Clear invalid indicator on valid input
					if m.showInvalidIndicator && (isNumeric(char) || isOperator(char) || (char == "=" && m.input != "") || (char == "/" && m.operator == "/" && m.input == "") || isDecimalPoint(char)) {
						m.showInvalidIndicator = false
					}

					// Check for equals to trigger calculation
					if char == "=" && m.input != "" {
						// Calculate result and show with '=' prompt
						result := m.calculate()
						m.history = append(m.history, m.prompt+" "+m.input)
						m.history = append(m.history, "= "+result)

						// Reset for next calculation
						m.prompt = ">"
						m.input = ""
						m.firstValue = ""
						m.operator = ""
						m.lastResult = result
						m.currentState = stateWaitingFirstValue
					} else if char == "/" && m.operator == "/" && m.input == "" {
						// Check for double slash
						m.operator = "//"
						m.prompt = "//"
					} else if isOperator(char) && m.input != "" {
						// Chain calculation: calculate current result and continue with new operator
						result := m.calculate()
						m.history = append(m.history, m.prompt+" "+m.input)
						m.history = append(m.history, "= "+result)
						m.firstValue = result
						m.operator = char
						m.prompt = char
						m.input = ""
						m.lastResult = result
						// Stay in stateWaitingSecondValue
					} else if isOperator(char) && m.input == "" {
						// Change operator before entering second value
						m.operator = char
						m.prompt = char
					} else if isNumeric(char) {
						// Accept numeric input for second value
						m.input += char
					} else if isDecimalPoint(char) && canAcceptDecimalPoint(m.input) {
						// Accept decimal point if not already present
						m.input += char
					} else if isDecimalPoint(char) && !canAcceptDecimalPoint(m.input) {
						// Second decimal point - show invalid indicator
						m.showInvalidIndicator = true
						return m, clearInvalidIndicatorAfter(2 * time.Second)
					} else {
						// Invalid character - show indicator
						m.showInvalidIndicator = true
						return m, clearInvalidIndicatorAfter(2 * time.Second)
					}
				}
			}
		}
	}

	return m, nil
}

func clearInvalidIndicatorAfter(duration time.Duration) tea.Cmd {
	return tea.Tick(duration, func(t time.Time) tea.Msg {
		return clearInvalidIndicatorMsg{}
	})
}

func (m Model) View() string {
	var output strings.Builder

	// Show history
	for _, line := range m.history {
		output.WriteString(line + "\n")
	}

	// Show current prompt and input with focus styling
	if m.focused {
		// Normal color prompt
		output.WriteString(promptStyle.Render(m.prompt) + " " + m.input)
	} else {
		// Greyed-out prompt when not focused
		output.WriteString(blurredPromptStyle.Render(m.prompt) + " " + m.input)
	}

	// Show error message
	if m.showError {
		output.WriteString(" error")
	}

	// Show invalid character indicator
	if m.showInvalidIndicator {
		output.WriteString(" x")
	}

	// Show cursor when focused
	if m.focused {
		output.WriteString("_")
	}

	return output.String()
}

func isNumeric(s string) bool {
	return len(s) == 1 && s[0] >= '0' && s[0] <= '9'
}

func isOperator(s string) bool {
	return s == "+" || s == "-" || s == "*" || s == "/"
}

func isDecimalPoint(s string) bool {
	return s == "."
}

func canAcceptDecimalPoint(input string) bool {
	return !strings.Contains(input, ".")
}

func (m Model) calculate() string {
	first, err := ParseNumber(m.firstValue)
	if err != nil {
		return "error"
	}

	second, err := ParseNumber(m.input)
	if err != nil {
		return "error"
	}

	var result float64
	switch m.operator {
	case "+":
		result, err = Add(first, second)
	case "-":
		result, err = Subtract(first, second)
	case "*":
		result, err = Multiply(first, second)
	case "/":
		result, err = Divide(first, second)
	case "//":
		result, err = IntegerDivide(first, second)
	}

	if err != nil {
		return "error"
	}

	return formatNumber(result)
}

func formatNumber(n float64) string {
	// For now, simple formatting
	if n == float64(int64(n)) {
		return fmt.Sprintf("%d", int64(n))
	}
	return fmt.Sprintf("%g", n)
}

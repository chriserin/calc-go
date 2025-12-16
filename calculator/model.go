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
type clearInputHighlightMsg struct{}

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
	lastResultWithCommas bool
	lastFirstValue       string
	lastOperator         string
	lastSecondValue      string
	showInvalidIndicator bool
	showError            bool
	showInputHighlight   bool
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
	case clearInputHighlightMsg:
		m.showInputHighlight = false
		return m, nil
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "backspace":
			// Handle backspace
			// Clear invalid character indicator if showing
			if m.showInvalidIndicator {
				m.showInvalidIndicator = false
			} else if m.showError {
				// Clear error and input
				m.showError = false
				m.input = ""
			} else if m.input != "" {
				// Delete last character from input
				m.input = m.input[:len(m.input)-1]
			} else if m.currentState == stateWaitingSecondValue {
				// Backspace from operator prompt with empty input - revert to operator state
				m.prompt = ">"
				m.operator = ""
				m.currentState = stateWaitingOperator
			} else if m.currentState == stateWaitingOperator {
				// Backspace from empty prompt after first operand - restore first operand
				m.input = m.firstValue
				m.firstValue = ""
				m.currentState = stateWaitingFirstValue

				// Remove first value line from history
				if len(m.history) > 0 {
					m.history = m.history[:len(m.history)-1]
				}
			} else if m.currentState == stateWaitingFirstValue && m.lastOperator != "" {
				// Backspace from empty prompt after result - restore previous calculation state
				m.firstValue = m.lastFirstValue
				m.operator = m.lastOperator
				m.input = m.lastSecondValue
				m.prompt = m.lastOperator
				m.currentState = stateWaitingSecondValue

				// Remove result line and second value line from history
				if len(m.history) >= 2 {
					m.history = m.history[:len(m.history)-2]
				} else if len(m.history) == 1 {
					m.history = m.history[:len(m.history)-1]
				}

				// Clear saved state
				m.lastFirstValue = ""
				m.lastOperator = ""
				m.lastSecondValue = ""
			}
			return m, nil
		case "enter":
			if m.currentState == stateWaitingFirstValue && m.input != "" {
				// Normalize input (convert trailing "." to ".0")
				m.input = normalizeInput(m.input)
				// Move to waiting for operator
				m.history = append(m.history, m.prompt+" "+m.input)
				m.firstValue = m.input
				m.input = ""
				m.currentState = stateWaitingOperator
			} else if m.currentState == stateWaitingSecondValue && m.input != "" {
				// Normalize input (convert trailing "." to ".0")
				m.input = normalizeInput(m.input)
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

				// Save state for backspace undo
				m.lastFirstValue = m.firstValue
				m.lastOperator = m.operator
				m.lastSecondValue = m.input

				// Reset for next calculation
				m.prompt = ">"
				m.input = ""
				m.firstValue = ""
				m.operator = ""
				m.lastResult = result
				// Track whether result has commas
				m.lastResultWithCommas = strings.Contains(m.lastFirstValue, ",") || strings.Contains(m.lastSecondValue, ",")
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
						// Normalize input (convert trailing "." to ".0")
						m.input = normalizeInput(m.input)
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
						// Check for invalid second leading zero
						if m.input == "0" && char == "0" {
							m.showInputHighlight = true
							return m, clearInputHighlightAfter(2 * time.Second)
						}
						// Replace leading zero with non-zero digit
						if m.input == "0" && char != "0" {
							m.input = char
						} else {
							// Accept numeric input
							m.input += char
						}
					} else if isDecimalPoint(char) {
						return m.handleDecimalPoint()
					} else if isComma(char) && m.input == "" && m.lastResult != "" {
						// Toggle comma formatting in the last result
						return m.toggleResultCommas()
					} else if isComma(char) && canAcceptComma(m.input) {
						// Accept comma as thousands separator
						m.input += char
					} else if isComma(char) && !canAcceptComma(m.input) {
						return m.handleInvalidCharacter()
					} else {
						return m.handleInvalidCharacter()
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
						return m.handleInvalidCharacter()
					}
				} else if m.currentState == stateWaitingSecondValue {
					// Clear error on valid input
					if m.showError && (isNumeric(char) || isDecimalPoint(char)) {
						m.showError = false
					}

					// Clear invalid indicator on valid input
					if m.showInvalidIndicator && (isNumeric(char) || isOperator(char) || char == "=" || (char == "/" && m.operator == "/" && m.input == "") || isDecimalPoint(char)) {
						m.showInvalidIndicator = false
					}

					// Check for equals to trigger calculation
					if char == "=" && m.input != "" {
						m.completeCalculation(true, "")
					} else if char == "=" && m.input == "" {
						// Show accumulated total when equals pressed without second value
						m.history = append(m.history, "= "+m.firstValue)

						// Save state for backspace undo
						m.lastFirstValue = m.firstValue
						m.lastOperator = m.operator
						m.lastSecondValue = ""

						m.prompt = ">"
						m.input = ""
						m.lastResult = m.firstValue
						// Track whether result has commas
						m.lastResultWithCommas = strings.Contains(m.firstValue, ",")
						m.firstValue = ""
						m.operator = ""
						m.currentState = stateWaitingFirstValue
					} else if char == "/" && m.operator == "/" && m.input == "" {
						// Check for double slash
						m.operator = "//"
						m.prompt = "//"
					} else if isOperator(char) && m.input != "" {
						// Chain calculation: calculate internally but don't show intermediate result
						m.completeCalculation(false, char)
					} else if char == "-" && (m.operator == "*" || m.operator == "/" || m.operator == "//") && m.input == "" {
						// Start negative number at multiplication/division operator prompts
						m.input += char
					} else if isOperator(char) && m.input == "" {
						// Change operator before entering second value
						m.operator = char
						m.prompt = char
					} else if isNumeric(char) {
						// Check for invalid second leading zero
						if m.input == "0" && char == "0" {
							m.showInputHighlight = true
							return m, clearInputHighlightAfter(2 * time.Second)
						}
						// Replace leading zero with non-zero digit
						if m.input == "0" && char != "0" {
							m.input = char
						} else {
							// Accept numeric input for second value
							m.input += char
						}
					} else if isDecimalPoint(char) {
						return m.handleDecimalPoint()
					} else if isComma(char) && canAcceptComma(m.input) {
						// Accept comma as thousands separator
						m.input += char
					} else if isComma(char) && !canAcceptComma(m.input) {
						return m.handleInvalidCharacter()
					} else {
						return m.handleInvalidCharacter()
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

func clearInputHighlightAfter(duration time.Duration) tea.Cmd {
	return tea.Tick(duration, func(t time.Time) tea.Msg {
		return clearInputHighlightMsg{}
	})
}

// completeCalculation performs calculation and updates model state
// If showResult is true, adds result line to history and resets to initial state
// If showResult is false, continues chaining with the result as new firstValue
func (m *Model) completeCalculation(showResult bool, nextOperator string) {
	// Normalize input (convert trailing "." to ".0")
	m.input = normalizeInput(m.input)
	result := m.calculate()
	m.history = append(m.history, m.prompt+" "+m.input)

	if showResult {
		m.history = append(m.history, "= "+result)

		// Save state for backspace undo
		m.lastFirstValue = m.firstValue
		m.lastOperator = m.operator
		m.lastSecondValue = m.input

		m.prompt = ">"
		m.input = ""
		m.firstValue = ""
		m.operator = ""
		m.lastResult = result
		// Track whether result has commas
		m.lastResultWithCommas = strings.Contains(m.lastFirstValue, ",") || strings.Contains(m.lastSecondValue, ",")
		m.currentState = stateWaitingFirstValue
	} else {
		m.firstValue = result
		m.operator = nextOperator
		m.prompt = nextOperator
		m.input = ""
	}
}

// handleDecimalPoint handles decimal point input
func (m *Model) handleDecimalPoint() (Model, tea.Cmd) {
	if canAcceptDecimalPoint(m.input) {
		// Auto-convert leading decimal point to "0."
		if m.input == "" {
			m.input = "0."
		} else {
			m.input += "."
		}
		return *m, nil
	}
	// Second decimal point - show invalid indicator
	m.showInvalidIndicator = true
	return *m, clearInvalidIndicatorAfter(2 * time.Second)
}

// handleInvalidCharacter shows invalid character indicator
func (m *Model) handleInvalidCharacter() (Model, tea.Cmd) {
	m.showInvalidIndicator = true
	return *m, clearInvalidIndicatorAfter(2 * time.Second)
}

func (m Model) View() string {
	var output strings.Builder

	// Show history
	for _, line := range m.history {
		output.WriteString(line + "\n")
	}

	// Show current prompt and input with focus styling
	var inputDisplay string
	if m.showInputHighlight {
		// Highlight input with background color
		highlightStyle := lipgloss.NewStyle().Background(lipgloss.Color("240"))
		inputDisplay = highlightStyle.Render(m.input)
	} else {
		inputDisplay = m.input
	}

	if m.focused {
		// Normal color prompt
		output.WriteString(promptStyle.Render(m.prompt) + " " + inputDisplay)
	} else {
		// Greyed-out prompt when not focused
		output.WriteString(blurredPromptStyle.Render(m.prompt) + " " + inputDisplay)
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

func isComma(s string) bool {
	return s == ","
}

func canAcceptComma(input string) bool {
	// Can't have comma at start
	if input == "" || input == "-" {
		return false
	}

	// Can't have comma after decimal point
	if strings.Contains(input, ".") {
		return false
	}

	// Can't have consecutive commas
	if strings.HasSuffix(input, ",") {
		return false
	}

	// Count digits since last comma (or start)
	lastCommaIdx := strings.LastIndex(input, ",")
	var digitsSinceComma int
	if lastCommaIdx == -1 {
		// No comma yet, count all digits
		digitsSinceComma = countDigits(input)
	} else {
		// Count digits after last comma
		digitsSinceComma = countDigits(input[lastCommaIdx+1:])
	}

	// Must have at least 1 digit and exactly 3 digits if there's already a comma
	if lastCommaIdx != -1 && digitsSinceComma != 3 {
		return false
	}

	return true
}

func countDigits(s string) int {
	count := 0
	for _, c := range s {
		if c >= '0' && c <= '9' {
			count++
		}
	}
	return count
}

func countDecimalPlaces(s string) int {
	// Remove commas from the string
	s = strings.ReplaceAll(s, ",", "")

	// Find decimal point
	decimalIdx := strings.Index(s, ".")
	if decimalIdx == -1 {
		return 0
	}

	// Count characters after decimal point
	return len(s) - decimalIdx - 1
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

	var result Number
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
		if err == ErrOverflow {
			return "overflow"
		}
		return "error"
	}

	// Use commas if either operand had commas
	useCommas := strings.Contains(m.firstValue, ",") || strings.Contains(m.input, ",")

	// Get maximum decimal places from inputs
	firstDecimals := countDecimalPlaces(m.firstValue)
	secondDecimals := countDecimalPlaces(m.input)
	maxDecimals := firstDecimals
	if secondDecimals > maxDecimals {
		maxDecimals = secondDecimals
	}

	return formatNumber(result, useCommas, maxDecimals)
}

func formatNumber(n Number, useCommas bool, decimalPlaces int) string {
	var result string

	// If it's an integer result, format as integer
	if n.IsInteger() {
		result = fmt.Sprintf("%d", n.AsInt())
	} else if decimalPlaces > 0 {
		// Format with specified decimal places
		formatStr := fmt.Sprintf("%%.%df", decimalPlaces)
		result = fmt.Sprintf(formatStr, n.AsFloat())
	} else if n.AsFloat() == float64(int64(n.AsFloat())) {
		// Integer-valued float when no decimal places specified
		result = fmt.Sprintf("%d", int64(n.AsFloat()))
	} else {
		// Use default formatting
		result = fmt.Sprintf("%g", n.AsFloat())
	}

	// Add commas if requested and number is large enough
	if useCommas {
		return addCommas(result)
	}
	return result
}

func addCommas(s string) string {
	// Handle negative numbers
	negative := false
	if strings.HasPrefix(s, "-") {
		negative = true
		s = s[1:]
	}

	// Split on decimal point
	parts := strings.Split(s, ".")
	intPart := parts[0]

	// Add commas to integer part
	if len(intPart) > 3 {
		var result strings.Builder
		for i, digit := range intPart {
			if i > 0 && (len(intPart)-i)%3 == 0 {
				result.WriteRune(',')
			}
			result.WriteRune(digit)
		}
		intPart = result.String()
	}

	// Reconstruct number
	if negative {
		intPart = "-" + intPart
	}
	if len(parts) > 1 {
		return intPart + "." + parts[1]
	}
	return intPart
}

// normalizeInput converts trailing decimal point to ".0"
func normalizeInput(input string) string {
	if strings.HasSuffix(input, ".") {
		return input + "0"
	}
	return input
}

// toggleResultCommas toggles comma formatting in the last result
func (m *Model) toggleResultCommas() (Model, tea.Cmd) {
	if m.lastResult == "" || len(m.history) == 0 {
		return *m, nil
	}

	// Toggle the comma flag
	m.lastResultWithCommas = !m.lastResultWithCommas

	// Parse the last result to get the Number
	num, err := ParseNumber(m.lastResult)
	if err != nil {
		return *m, nil
	}

	// Get decimal places from the original result
	decimalPlaces := countDecimalPlaces(m.lastResult)

	// Reformat with the new comma setting
	newResult := formatNumber(num, m.lastResultWithCommas, decimalPlaces)

	// Update lastResult
	m.lastResult = newResult

	// Find and update the last result line in history (starts with "= ")
	for i := len(m.history) - 1; i >= 0; i-- {
		if strings.HasPrefix(m.history[i], "= ") {
			m.history[i] = "= " + newResult
			break
		}
	}

	return *m, nil
}

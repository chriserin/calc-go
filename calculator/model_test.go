package calculator

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestScenarioStartCalculator(t *testing.T) {
	m := New()
	view := m.View()

	if !strings.Contains(view, ">") {
		t.Errorf("Expected prompt '>' in view, got: %s", view)
	}
}

func TestScenarioEnterValue(t *testing.T) {
	m := New()

	// User enters '5'
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'5'}})
	m = updated.(Model)
	view := m.View()

	if !strings.Contains(view, "> 5") {
		t.Errorf("Expected '> 5' in view after entering 5, got: %s", view)
	}

	// User hits enter
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)
	view = m.View()

	// Check that the value moved to history and prompt is on next line
	lines := strings.Split(view, "\n")
	if len(lines) < 2 {
		t.Errorf("Expected at least 2 lines after enter, got: %s", view)
	}

	if !strings.Contains(lines[0], "> 5") {
		t.Errorf("Expected first line to contain '> 5', got: %s", lines[0])
	}

	if !strings.Contains(lines[1], ">") {
		t.Errorf("Expected second line to have prompt '>', got: %s", lines[1])
	}
}

func TestScenarioExitCalculator(t *testing.T) {
	m := New()

	// User presses Ctrl+C
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})

	if cmd == nil {
		t.Error("Expected Quit command when Ctrl+C is pressed")
	}
}

func TestScenarioEnterOperator(t *testing.T) {
	m := New()

	// User enters '5' and hits enter
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'5'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	// User enters '+'
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'+'}})
	m = updated.(Model)
	view := m.View()

	// Check that prompt changed to '+'
	lines := strings.Split(view, "\n")
	if len(lines) < 2 {
		t.Errorf("Expected at least 2 lines, got: %s", view)
	}

	if !strings.Contains(lines[1], "+") {
		t.Errorf("Expected prompt to change to '+', got: %s", lines[1])
	}
}

func TestIsNumeric(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"0", true},
		{"5", true},
		{"9", true},
		{"a", false},
		{"+", false},
		{"", false},
		{"12", false},
	}

	for _, tt := range tests {
		got := isNumeric(tt.input)
		if got != tt.want {
			t.Errorf("isNumeric(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestScenarioCalculateResult(t *testing.T) {
	m := New()

	// User enters '5' and hits enter
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'5'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	// User enters '+'
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'+'}})
	m = updated.(Model)

	// User enters '3' and hits enter
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'3'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	view := m.View()
	lines := strings.Split(view, "\n")

	// Should have: "> 5", "+ 3", "8", "> "
	if len(lines) < 4 {
		t.Errorf("Expected at least 4 lines, got: %s", view)
	}

	if !strings.Contains(lines[0], "> 5") {
		t.Errorf("Expected first line '> 5', got: %s", lines[0])
	}

	if !strings.Contains(lines[1], "+ 3") {
		t.Errorf("Expected second line '+ 3', got: %s", lines[1])
	}

	if !strings.Contains(lines[2], "8") {
		t.Errorf("Expected result '8' on third line, got: %s", lines[2])
	}

	if !strings.Contains(lines[3], ">") {
		t.Errorf("Expected prompt '>' on fourth line, got: %s", lines[3])
	}
}

func TestScenarioSubtract(t *testing.T) {
	m := New()

	// 10 - 3 = 7
	m = performCalculation(t, m, "1", "0", "-", "3")

	view := m.View()
	if !strings.Contains(view, "7") {
		t.Errorf("Expected result '7', got: %s", view)
	}
}

func TestScenarioMultiply(t *testing.T) {
	m := New()

	// 4 * 5 = 20
	m = performCalculation(t, m, "4", "*", "5")

	view := m.View()
	if !strings.Contains(view, "20") {
		t.Errorf("Expected result '20', got: %s", view)
	}
}

func TestScenarioDivide(t *testing.T) {
	m := New()

	// 10 / 4 = 2.5
	m = performCalculation(t, m, "1", "0", "/", "4")

	view := m.View()
	if !strings.Contains(view, "2.5") {
		t.Errorf("Expected result '2.5', got: %s", view)
	}
}

func performCalculation(t *testing.T, m Model, digits ...string) Model {
	t.Helper()
	var updated tea.Model

	inOperator := false
	for _, d := range digits {
		if isOperator(d) {
			if !inOperator {
				// Hit enter before operator
				updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
				m = updated.(Model)
				inOperator = true
			}
		}

		updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(d)})
		m = updated.(Model)
	}

	// Final enter
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	return m
}

func TestScenarioIntegerDivision(t *testing.T) {
	m := New()

	// User enters '10' and hits enter
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'1'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'0'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	// User enters '/'
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = updated.(Model)

	// Verify prompt is '/'
	if m.prompt != "/" {
		t.Errorf("Expected prompt '/', got: %s", m.prompt)
	}

	// User enters '/' again
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = updated.(Model)

	// Verify prompt is '//'
	if m.prompt != "//" {
		t.Errorf("Expected prompt '//', got: %s", m.prompt)
	}

	// User enters '3' and hits enter
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'3'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	// Result should be 3 (10 // 3 = 3)
	view := m.View()
	if !strings.Contains(view, "3") {
		t.Errorf("Expected result '3', got: %s", view)
	}
}

func TestScenarioChainCalculations(t *testing.T) {
	m := New()

	// First calculation: 5 + 3 = 8
	m = performCalculation(t, m, "5", "+", "3")

	view := m.View()
	if !strings.Contains(view, "8") {
		t.Errorf("Expected result '8', got: %s", view)
	}

	// Chain calculation: 8 * 2 = 16
	// User enters '*' without entering a new value
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'*'}})
	m = updated.(Model)

	// Verify prompt is '*'
	if m.prompt != "*" {
		t.Errorf("Expected prompt '*', got: %s", m.prompt)
	}

	// User enters '2' and hits enter
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	// Result should be 16
	view = m.View()
	if !strings.Contains(view, "16") {
		t.Errorf("Expected result '16', got: %s", view)
	}
}

func TestScenarioChangeOperator(t *testing.T) {
	m := New()

	// User enters '5' and hits enter
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'5'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	// User enters '+'
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'+'}})
	m = updated.(Model)

	if m.prompt != "+" {
		t.Errorf("Expected prompt '+', got: %s", m.prompt)
	}

	// User changes mind and enters '-'
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'-'}})
	m = updated.(Model)

	if m.prompt != "-" {
		t.Errorf("Expected prompt changed to '-', got: %s", m.prompt)
	}

	// User enters '3' and hits enter, result should be 5 - 3 = 2
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'3'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	view := m.View()
	if !strings.Contains(view, "2") {
		t.Errorf("Expected result '2', got: %s", view)
	}
}

func TestScenarioMultiplyByNegative(t *testing.T) {
	m := New()

	// User enters '5' and hits enter
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'5'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	// User enters '*'
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'*'}})
	m = updated.(Model)

	if m.prompt != "*" {
		t.Errorf("Expected prompt '*', got: %s", m.prompt)
	}

	// User enters '-3' and hits enter
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'-'}})
	m = updated.(Model)

	// Should have '-' in input, not change operator
	if m.input != "-" {
		t.Errorf("Expected input '-', got: %s", m.input)
	}
	if m.prompt != "*" {
		t.Errorf("Expected prompt to remain '*', got: %s", m.prompt)
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'3'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	// Result should be -15
	view := m.View()
	if !strings.Contains(view, "-15") {
		t.Errorf("Expected result '-15', got: %s", view)
	}
}

func TestScenarioBackspaceAfterResult(t *testing.T) {
	m := New()

	// User enters '5' and hits enter
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'5'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	// User enters '+'
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'+'}})
	m = updated.(Model)

	// User enters '3' and hits enter
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'3'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	// Should see result 8 and be at '>' prompt
	view := m.View()
	if !strings.Contains(view, "= 8") {
		t.Errorf("Expected result '= 8', got: %s", view)
	}
	if m.prompt != ">" {
		t.Errorf("Expected prompt '>', got: %s", m.prompt)
	}

	// User presses backspace
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyBackspace})
	m = updated.(Model)

	// Should restore to '+' prompt with '3' in input
	if m.prompt != "+" {
		t.Errorf("Expected prompt '+', got: %s", m.prompt)
	}
	if m.input != "3" {
		t.Errorf("Expected input '3', got: %s", m.input)
	}
	if m.firstValue != "5" {
		t.Errorf("Expected firstValue '5', got: %s", m.firstValue)
	}

	// History should no longer contain result line
	view = m.View()
	if strings.Contains(view, "= 8") {
		t.Errorf("Expected result line to be removed from view, got: %s", view)
	}
}

func TestScenarioBackspaceAfterFirstOperand(t *testing.T) {
	m := New()

	// User enters '5' and hits enter
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'5'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	// Should be in stateWaitingOperator with prompt '>'
	if m.prompt != ">" {
		t.Errorf("Expected prompt '>', got: %s", m.prompt)
	}
	if m.firstValue != "5" {
		t.Errorf("Expected firstValue '5', got: %s", m.firstValue)
	}
	if m.input != "" {
		t.Errorf("Expected empty input, got: %s", m.input)
	}

	// User presses backspace
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyBackspace})
	m = updated.(Model)

	// Should restore to '>' prompt with '5' in input
	if m.prompt != ">" {
		t.Errorf("Expected prompt '>', got: %s", m.prompt)
	}
	if m.input != "5" {
		t.Errorf("Expected input '5', got: %s", m.input)
	}
	if m.firstValue != "" {
		t.Errorf("Expected empty firstValue, got: %s", m.firstValue)
	}

	// History should no longer contain the first value line
	view := m.View()
	if strings.Count(view, "> 5") > 1 {
		t.Errorf("Expected only one '> 5' in view (current line), got: %s", view)
	}
}

func TestScenarioInvalidSecondLeadingZero(t *testing.T) {
	m := New()

	// User enters '0'
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'0'}})
	m = updated.(Model)

	// Should have '0' in input
	if m.input != "0" {
		t.Errorf("Expected input '0', got: %s", m.input)
	}

	// User enters another '0'
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'0'}})
	m = updated.(Model)

	// Second '0' should not be added
	if m.input != "0" {
		t.Errorf("Expected input to remain '0', got: %s", m.input)
	}

	// Should show input highlight feedback
	if !m.showInputHighlight {
		t.Errorf("Expected showInputHighlight to be true")
	}
}

func TestScenarioNonZeroDigitReplacesLeadingZero(t *testing.T) {
	m := New()

	// User enters '0'
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'0'}})
	m = updated.(Model)

	// Should have '0' in input
	if m.input != "0" {
		t.Errorf("Expected input '0', got: %s", m.input)
	}

	// User enters '7'
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'7'}})
	m = updated.(Model)

	// Input should be replaced with '7'
	if m.input != "7" {
		t.Errorf("Expected input '7', got: %s", m.input)
	}
}

func TestScenarioDecimalPrecision(t *testing.T) {
	m := New()

	// User enters '5.00' and hits enter
	for _, r := range []rune{'5', '.', '0', '0'} {
		updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = updated.(Model)
	}
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	// User enters '+'
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'+'}})
	m = updated.(Model)

	// User enters '3.0' and hits enter
	for _, r := range []rune{'3', '.', '0'} {
		updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = updated.(Model)
	}
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	// Result should be '8.00' (matching max decimal places from inputs)
	view := m.View()
	if !strings.Contains(view, "= 8.00") {
		t.Errorf("Expected result '= 8.00', got: %s", view)
	}
}

func TestScenarioTrailingZeros(t *testing.T) {
	m := New()

	// User enters '5.5' and hits enter
	for _, r := range []rune{'5', '.', '5'} {
		updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = updated.(Model)
	}
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	// User enters '+'
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'+'}})
	m = updated.(Model)

	// User enters '0.5' and hits enter
	for _, r := range []rune{'0', '.', '5'} {
		updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = updated.(Model)
	}
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	// Result should be '6.0' (with trailing zero to match precision)
	view := m.View()
	if !strings.Contains(view, "= 6.0") {
		t.Errorf("Expected result '= 6.0', got: %s", view)
	}
}

func TestScenarioOverflow(t *testing.T) {
	m := New()

	// Enter max int64 (9223372036854775807)
	largeNum := "9223372036854775807"
	for _, r := range largeNum {
		updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = updated.(Model)
	}
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	// User enters '*'
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'*'}})
	m = updated.(Model)

	// User enters '2' and hits enter - this will cause overflow
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	// Should display 'overflow'
	view := m.View()
	if !strings.Contains(view, "= overflow") {
		t.Errorf("Expected result '= overflow', got: %s", view)
	}
}

func TestScenarioBackspaceRemovesInvalidIndicator(t *testing.T) {
	m := New()

	// User enters an invalid character 'a'
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	m = updated.(Model)

	// Should show invalid indicator
	if !m.showInvalidIndicator {
		t.Errorf("Expected showInvalidIndicator to be true")
	}

	// User presses backspace
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyBackspace})
	m = updated.(Model)

	// Invalid indicator should be cleared
	if m.showInvalidIndicator {
		t.Errorf("Expected showInvalidIndicator to be false after backspace")
	}
}

func TestScenarioBackspaceRemovesError(t *testing.T) {
	m := New()

	// User enters '5' and hits enter
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'5'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	// User enters '/'
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = updated.(Model)

	// User enters '0' and hits enter - triggers division by zero error
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'0'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	// Should show error
	if !m.showError {
		t.Errorf("Expected showError to be true after dividing by zero")
	}
	if m.input != "" {
		t.Errorf("Expected input to be cleared after error, got: %s", m.input)
	}

	// User presses backspace
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyBackspace})
	m = updated.(Model)

	// Error should be cleared and input should be empty
	if m.showError {
		t.Errorf("Expected showError to be false after backspace")
	}
	if m.input != "" {
		t.Errorf("Expected input to be empty after backspace, got: %s", m.input)
	}
	if m.prompt != "/" {
		t.Errorf("Expected prompt to remain '/', got: %s", m.prompt)
	}
}

func TestScenarioBackspaceFromDoubleSlash(t *testing.T) {
	m := New()

	// User enters '10' and hits enter
	for _, r := range []rune{'1', '0'} {
		updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = updated.(Model)
	}
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	// User enters '/' then '/' again to get '//' prompt
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = updated.(Model)

	// Should be at '//' prompt
	if m.prompt != "//" {
		t.Errorf("Expected prompt '//', got: %s", m.prompt)
	}

	// User presses backspace
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyBackspace})
	m = updated.(Model)

	// Should revert to '>' prompt (removing both slashes)
	if m.prompt != ">" {
		t.Errorf("Expected prompt '>', got: %s", m.prompt)
	}
	if m.operator != "" {
		t.Errorf("Expected operator to be cleared, got: %s", m.operator)
	}
	if m.currentState != stateWaitingOperator {
		t.Errorf("Expected state to be stateWaitingOperator")
	}
}

func TestIsOperator(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"+", true},
		{"-", true},
		{"*", true},
		{"/", true},
		{"5", false},
		{"a", false},
		{"", false},
	}

	for _, tt := range tests {
		got := isOperator(tt.input)
		if got != tt.want {
			t.Errorf("isOperator(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestScenarioOperatorAfterValueWithoutEnter(t *testing.T) {
	m := New()

	// User enters '5' (but doesn't hit enter)
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'5'}})
	m = updated.(Model)

	// Verify input contains '5' and we're still on first line
	view := m.View()
	if !strings.Contains(view, "> 5") {
		t.Errorf("Expected '> 5' in view, got: %s", view)
	}

	// User enters '+' operator
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'+'}})
	m = updated.(Model)

	// Verify that a new line is displayed and prompt changed to '+'
	view = m.View()
	lines := strings.Split(view, "\n")

	if len(lines) < 2 {
		t.Errorf("Expected at least 2 lines after entering operator, got: %s", view)
	}

	// First line should show the value we entered
	if !strings.Contains(lines[0], "> 5") {
		t.Errorf("Expected first line to contain '> 5', got: %s", lines[0])
	}

	// Second line should have the operator prompt
	if !strings.Contains(lines[1], "+") {
		t.Errorf("Expected second line to have '+' prompt, got: %s", lines[1])
	}

	// Verify we can now enter the second value and calculate
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'3'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	view = m.View()
	if !strings.Contains(view, "8") {
		t.Errorf("Expected result '8', got: %s", view)
	}
}

func TestScenarioEqualsAfterSecondValue(t *testing.T) {
	m := New()

	// User enters '5' and then '+'
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'5'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'+'}})
	m = updated.(Model)

	// User enters '3'
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'3'}})
	m = updated.(Model)

	// User enters '='
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'='}})
	m = updated.(Model)

	// Verify the view shows the result with '=' prompt
	view := m.View()
	lines := strings.Split(view, "\n")

	// Should have: "> 5", "+ 3", "= 8", "> "
	if len(lines) < 4 {
		t.Errorf("Expected at least 4 lines, got: %s", view)
	}

	// First line: "> 5"
	if !strings.Contains(lines[0], "> 5") {
		t.Errorf("Expected first line '> 5', got: %s", lines[0])
	}

	// Second line: "+ 3"
	if !strings.Contains(lines[1], "+ 3") {
		t.Errorf("Expected second line '+ 3', got: %s", lines[1])
	}

	// Third line: "= 8"
	if !strings.Contains(lines[2], "= 8") {
		t.Errorf("Expected third line '= 8', got: %s", lines[2])
	}

	// Fourth line: "> "
	if !strings.Contains(lines[3], ">") {
		t.Errorf("Expected fourth line to have '>' prompt, got: %s", lines[3])
	}
}

func TestScenarioInvalidCharacterAtValuePrompt(t *testing.T) {
	m := New()

	// User enters invalid character 'a'
	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	m = updated.(Model)

	// Character should not be displayed in input
	if m.input != "" {
		t.Errorf("Expected input to be empty after invalid char, got: %s", m.input)
	}

	// Invalid indicator should be shown
	if !m.showInvalidIndicator {
		t.Error("Expected showInvalidIndicator to be true")
	}

	// View should show 'x' indicator
	view := m.View()
	if !strings.Contains(view, "x") {
		t.Errorf("Expected 'x' indicator in view, got: %s", view)
	}

	// Should return a command to clear the indicator
	if cmd == nil {
		t.Error("Expected a command to clear indicator")
	}
}

func TestScenarioInvalidCharacterAtOperatorPrompt(t *testing.T) {
	m := New()

	// User enters '5' and hits enter
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'5'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	// Now at operator prompt, enter invalid character 'z'
	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'z'}})
	m = updated.(Model)

	// Invalid indicator should be shown
	if !m.showInvalidIndicator {
		t.Error("Expected showInvalidIndicator to be true at operator prompt")
	}

	// View should show 'x' indicator
	view := m.View()
	if !strings.Contains(view, "x") {
		t.Errorf("Expected 'x' indicator in view at operator prompt, got: %s", view)
	}

	// Should return a command to clear the indicator
	if cmd == nil {
		t.Error("Expected a command to clear indicator at operator prompt")
	}
}

func TestScenarioInvalidCharacterAtSecondValuePrompt(t *testing.T) {
	m := New()

	// User enters '5' and then '+'
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'5'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'+'}})
	m = updated.(Model)

	// Now at second value prompt, enter invalid character 'x'
	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	m = updated.(Model)

	// Invalid indicator should be shown
	if !m.showInvalidIndicator {
		t.Error("Expected showInvalidIndicator to be true at second value prompt")
	}

	// View should show 'x' indicator
	view := m.View()
	if !strings.Contains(view, "x") {
		t.Errorf("Expected 'x' indicator in view at second value prompt, got: %s", view)
	}

	// Should return a command to clear the indicator
	if cmd == nil {
		t.Error("Expected a command to clear indicator at second value prompt")
	}
}

func TestScenarioDivisionByZeroWithRecovery(t *testing.T) {
	m := New()

	// User enters '5' and then '/'
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'5'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = updated.(Model)

	// User enters '0' and hits enter
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'0'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	// Error should be displayed
	if !m.showError {
		t.Error("Expected showError to be true after division by zero")
	}

	// View should show 'error'
	view := m.View()
	if !strings.Contains(view, "error") {
		t.Errorf("Expected 'error' in view, got: %s", view)
	}

	// Prompt should remain '/'
	if m.prompt != "/" {
		t.Errorf("Expected prompt to remain '/', got: %s", m.prompt)
	}

	// Should still be in stateWaitingSecondValue
	if m.currentState != stateWaitingSecondValue {
		t.Errorf("Expected to remain in stateWaitingSecondValue")
	}

	// User enters '3' (valid input)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'3'}})
	m = updated.(Model)

	// Error should disappear
	if m.showError {
		t.Error("Expected showError to be false after valid input")
	}

	// View should not show 'error'
	view = m.View()
	if strings.Contains(view, "error") {
		t.Errorf("Expected 'error' to disappear, got: %s", view)
	}

	// Input should show '3'
	if !strings.Contains(view, "/ 3") {
		t.Errorf("Expected input '3' in view, got: %s", view)
	}

	// User hits enter
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	// Should calculate result (5/3 = 1.666...)
	view = m.View()
	if !strings.Contains(view, "1.6") {
		t.Errorf("Expected result containing '1.6', got: %s", view)
	}

	// Prompt should be '>'
	if m.prompt != ">" {
		t.Errorf("Expected prompt to be '>', got: %s", m.prompt)
	}
}

func TestScenarioApplicationFocusPromptIndication(t *testing.T) {
	m := New()

	// Initially focused
	if !m.focused {
		t.Error("Expected calculator to start focused")
	}

	// View should show cursor when focused
	view := m.View()
	if !strings.Contains(view, "_") {
		t.Errorf("Expected cursor '_' in view when focused, got: %s", view)
	}

	// Application loses focus
	updated, _ := m.Update(tea.BlurMsg{})
	m = updated.(Model)

	// Should be unfocused
	if m.focused {
		t.Error("Expected focused to be false after blur")
	}

	// View should not show cursor and prompt should be greyed out
	view = m.View()
	if strings.Contains(view, "_") {
		t.Errorf("Expected no cursor in view when blurred, got: %s", view)
	}
	// Check for grey color code (we'll verify styling in the view)

	// Application regains focus
	updated, _ = m.Update(tea.FocusMsg{})
	m = updated.(Model)

	// Should be focused again
	if !m.focused {
		t.Error("Expected focused to be true after focus msg")
	}

	// View should show cursor again
	view = m.View()
	if !strings.Contains(view, "_") {
		t.Errorf("Expected cursor '_' in view when refocused, got: %s", view)
	}
}

func TestScenarioCalculateWithDecimalNumbers(t *testing.T) {
	m := New()

	// User enters '5.5'
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'5'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'.'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'5'}})
	m = updated.(Model)

	// Check input contains '5.5'
	if m.input != "5.5" {
		t.Errorf("Expected input '5.5', got: %s", m.input)
	}

	// Hit enter
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	// Enter '+'
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'+'}})
	m = updated.(Model)

	// User enters '2.3'
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'.'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'3'}})
	m = updated.(Model)

	// Hit enter
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	// Result should be 7.8
	view := m.View()
	if !strings.Contains(view, "7.8") {
		t.Errorf("Expected result '7.8' in view, got: %s", view)
	}
}

func TestScenarioEnterNegativeNumber(t *testing.T) {
	m := New()

	// User enters '-5'
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'-'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'5'}})
	m = updated.(Model)

	// Check input is '-5'
	if m.input != "-5" {
		t.Errorf("Expected input '-5', got: %s", m.input)
	}

	// Hit enter
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	// Enter '+'
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'+'}})
	m = updated.(Model)

	// User enters '3'
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'3'}})
	m = updated.(Model)

	// Hit enter
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	// Result should be -2
	view := m.View()
	if !strings.Contains(view, "-2") {
		t.Errorf("Expected result '-2' in view, got: %s", view)
	}
}

func TestScenarioMinusAtMinusOperatorPrompt(t *testing.T) {
	m := New()

	// User enters '5' and hits enter
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'5'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	// Enter '-' operator
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'-'}})
	m = updated.(Model)

	// Verify prompt is '-'
	if m.prompt != "-" {
		t.Errorf("Expected prompt '-', got: %s", m.prompt)
	}

	// Enter '-' again
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'-'}})
	m = updated.(Model)

	// Operator should still be '-'
	if m.operator != "-" {
		t.Errorf("Expected operator still '-', got: %s", m.operator)
	}

	// Input should be empty (no character added)
	if m.input != "" {
		t.Errorf("Expected input to be empty, got: %s", m.input)
	}

	// Should still be at operator prompt
	if m.prompt != "-" {
		t.Errorf("Expected prompt still '-', got: %s", m.prompt)
	}
}

func TestScenarioSecondDecimalPointInvalid(t *testing.T) {
	m := New()

	// User enters '5.5'
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'5'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'.'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'5'}})
	m = updated.(Model)

	// Verify input is '5.5'
	if m.input != "5.5" {
		t.Errorf("Expected input '5.5', got: %s", m.input)
	}

	// User enters another '.'
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'.'}})
	m = updated.(Model)

	// Should show invalid indicator
	if !m.showInvalidIndicator {
		t.Error("Expected invalid indicator to be shown")
	}

	// Input should still be '5.5' (decimal point not added)
	if m.input != "5.5" {
		t.Errorf("Expected input still '5.5', got: %s", m.input)
	}
}

func TestScenarioChainMultipleOperandsAndOperations(t *testing.T) {
	m := New()

	// User enters '5'
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'5'}})
	m = updated.(Model)

	// User enters '+' (auto-submit)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'+'}})
	m = updated.(Model)

	// Should be at '+' prompt
	if m.prompt != "+" {
		t.Errorf("Expected prompt '+', got: %s", m.prompt)
	}

	// User enters '5'
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'5'}})
	m = updated.(Model)

	// User enters '+' again (should calculate internally but not show intermediate result)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'+'}})
	m = updated.(Model)

	// Should NOT show intermediate result '= 10' in history
	view := m.View()
	if strings.Contains(view, "= 10") {
		t.Errorf("Should not show intermediate result '= 10' in view, got: %s", view)
	}

	// Should show the previous line in history
	if !strings.Contains(view, "+ 5") {
		t.Errorf("Expected '+ 5' in history, got: %s", view)
	}

	// Should be at '+' prompt
	if m.prompt != "+" {
		t.Errorf("Expected prompt '+', got: %s", m.prompt)
	}

	// User enters '5'
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'5'}})
	m = updated.(Model)

	// User enters '='
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'='}})
	m = updated.(Model)

	// Should show result '15'
	view = m.View()
	if !strings.Contains(view, "= 15") {
		t.Errorf("Expected result '= 15' in view, got: %s", view)
	}
}

func TestScenarioValidCommaAsThousandsSeparator(t *testing.T) {
	m := New()

	// User enters '1,000'
	for _, r := range []rune{'1', ',', '0', '0', '0'} {
		updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = updated.(Model)
	}

	// Verify input accepted
	if m.input != "1,000" {
		t.Errorf("Expected input '1,000', got: %s", m.input)
	}

	// Hit enter
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	// Enter '+'
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'+'}})
	m = updated.(Model)

	// User enters '500'
	for _, r := range []rune{'5', '0', '0'} {
		updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = updated.(Model)
	}

	// Hit enter
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	// Should show result '1,500'
	view := m.View()
	if !strings.Contains(view, "1,500") {
		t.Errorf("Expected result '1,500' in view, got: %s", view)
	}
}

func TestScenarioInvalidCommaAfterDecimalPoint(t *testing.T) {
	m := New()

	// User enters '5.5'
	for _, r := range []rune{'5', '.', '5'} {
		updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = updated.(Model)
	}

	// User enters ','
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{','}})
	m = updated.(Model)

	// Should show invalid indicator
	if !m.showInvalidIndicator {
		t.Error("Expected invalid indicator to be shown")
	}

	// Input should still be '5.5' (comma not added)
	if m.input != "5.5" {
		t.Errorf("Expected input '5.5', got: %s", m.input)
	}
}

func TestScenarioInvalidCommaAtStart(t *testing.T) {
	m := New()

	// User enters ','
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{','}})
	m = updated.(Model)

	// Should show invalid indicator
	if !m.showInvalidIndicator {
		t.Error("Expected invalid indicator to be shown")
	}

	// Input should be empty (comma not added)
	if m.input != "" {
		t.Errorf("Expected input empty, got: %s", m.input)
	}
}

func TestScenarioInvalidConsecutiveCommas(t *testing.T) {
	m := New()

	// User enters '1,'
	for _, r := range []rune{'1', ','} {
		updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = updated.(Model)
	}

	// User enters another ','
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{','}})
	m = updated.(Model)

	// Should show invalid indicator
	if !m.showInvalidIndicator {
		t.Error("Expected invalid indicator to be shown")
	}

	// Input should still be '1,' (second comma not added)
	if m.input != "1," {
		t.Errorf("Expected input '1,', got: %s", m.input)
	}
}

func TestScenarioValidSecondCommaAfterThreeDigits(t *testing.T) {
	m := New()

	// User enters '1,000,000'
	for _, r := range []rune{'1', ',', '0', '0', '0', ',', '0', '0', '0'} {
		updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = updated.(Model)
	}

	// Verify input accepted
	if m.input != "1,000,000" {
		t.Errorf("Expected input '1,000,000', got: %s", m.input)
	}

	// Hit enter
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	// Should transition to operator state
	if m.currentState != stateWaitingOperator {
		t.Errorf("Expected state stateWaitingOperator, got: %v", m.currentState)
	}
}

func TestScenarioInvalidSecondCommaFewerThanThreeDigits(t *testing.T) {
	m := New()

	// User enters '1,00'
	for _, r := range []rune{'1', ',', '0', '0'} {
		updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = updated.(Model)
	}

	// User enters ','
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{','}})
	m = updated.(Model)

	// Should show invalid indicator
	if !m.showInvalidIndicator {
		t.Error("Expected invalid indicator to be shown")
	}

	// Input should still be '1,00' (comma not added)
	if m.input != "1,00" {
		t.Errorf("Expected input '1,00', got: %s", m.input)
	}
}

func TestScenarioInvalidSecondCommaMoreThanThreeDigits(t *testing.T) {
	m := New()

	// User enters '1,0000'
	for _, r := range []rune{'1', ',', '0', '0', '0', '0'} {
		updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = updated.(Model)
	}

	// User enters ','
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{','}})
	m = updated.(Model)

	// Should show invalid indicator
	if !m.showInvalidIndicator {
		t.Error("Expected invalid indicator to be shown")
	}

	// Input should still be '1,0000' (comma not added)
	if m.input != "1,0000" {
		t.Errorf("Expected input '1,0000', got: %s", m.input)
	}
}

func TestScenarioBackspaceDeletesCharacters(t *testing.T) {
	m := New()

	// User enters '123'
	for _, r := range []rune{'1', '2', '3'} {
		updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = updated.(Model)
	}

	// Verify input is '123'
	if m.input != "123" {
		t.Errorf("Expected input '123', got: %s", m.input)
	}

	// Press backspace
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyBackspace})
	m = updated.(Model)

	// Should show '12'
	if m.input != "12" {
		t.Errorf("Expected input '12', got: %s", m.input)
	}

	// Press backspace again
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyBackspace})
	m = updated.(Model)

	// Should show '1'
	if m.input != "1" {
		t.Errorf("Expected input '1', got: %s", m.input)
	}

	// Press backspace again
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyBackspace})
	m = updated.(Model)

	// Should be empty
	if m.input != "" {
		t.Errorf("Expected input empty, got: %s", m.input)
	}

	// Should still be at '>' prompt
	if m.prompt != ">" {
		t.Errorf("Expected prompt '>', got: %s", m.prompt)
	}
}

func TestScenarioBackspaceFromOperatorPrompt(t *testing.T) {
	m := New()

	// User enters '5' and hits enter
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'5'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	// Enter '+'
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'+'}})
	m = updated.(Model)

	// Verify at '+' prompt
	if m.prompt != "+" {
		t.Errorf("Expected prompt '+', got: %s", m.prompt)
	}

	// Press backspace
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyBackspace})
	m = updated.(Model)

	// Should revert to '>' prompt on same line
	if m.prompt != ">" {
		t.Errorf("Expected prompt '>', got: %s", m.prompt)
	}

	// Should be back at stateWaitingOperator
	if m.currentState != stateWaitingOperator {
		t.Errorf("Expected state stateWaitingOperator, got: %v", m.currentState)
	}
}

func TestScenarioTotalValuesAfterOperatorPrompt(t *testing.T) {
	m := New()

	// User enters '5'
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'5'}})
	m = updated.(Model)

	// User enters '+' (auto-submit)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'+'}})
	m = updated.(Model)

	// Should be at '+' prompt
	if m.prompt != "+" {
		t.Errorf("Expected prompt '+', got: %s", m.prompt)
	}

	// User enters '5'
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'5'}})
	m = updated.(Model)

	// User enters '+' again (chain calculation)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'+'}})
	m = updated.(Model)

	// Should be at '+' prompt, firstValue should be 10 (5+5)
	if m.prompt != "+" {
		t.Errorf("Expected prompt '+', got: %s", m.prompt)
	}

	// User enters '=' without entering a second value
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'='}})
	m = updated.(Model)

	// Should show result '10'
	view := m.View()
	if !strings.Contains(view, "= 10") {
		t.Errorf("Expected result '= 10' in view, got: %s", view)
	}

	// Should be back at initial state
	if m.prompt != ">" {
		t.Errorf("Expected prompt '>', got: %s", m.prompt)
	}
}

func TestScenarioLeadingDecimalPointAutoConversion(t *testing.T) {
	m := New()

	// User enters '.' as first character
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'.'}})
	m = updated.(Model)

	// Should auto-convert to '0.'
	if m.input != "0." {
		t.Errorf("Expected input '0.', got: %s", m.input)
	}

	// User enters '5'
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'5'}})
	m = updated.(Model)

	// Should now be '0.5'
	if m.input != "0.5" {
		t.Errorf("Expected input '0.5', got: %s", m.input)
	}
}

func TestScenarioTrailingDecimalPointConversion(t *testing.T) {
	m := New()

	// User enters '5.'
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'5'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'.'}})
	m = updated.(Model)

	// Input should be '5.'
	if m.input != "5." {
		t.Errorf("Expected input '5.', got: %s", m.input)
	}

	// User hits enter
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	// Should have converted to '5.0' in history
	view := m.View()
	if !strings.Contains(view, "> 5.0") {
		t.Errorf("Expected '> 5.0' in view, got: %s", view)
	}

	// Should be at operator prompt
	if m.currentState != stateWaitingOperator {
		t.Errorf("Expected stateWaitingOperator, got: %v", m.currentState)
	}
}

func TestScenarioTrailingDecimalPointWithOperator(t *testing.T) {
	m := New()

	// User enters '5.' and then '+' (auto-submit)
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'5'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'.'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'+'}})
	m = updated.(Model)

	// Should have converted to '5.0' in history
	view := m.View()
	if !strings.Contains(view, "> 5.0") {
		t.Errorf("Expected '> 5.0' in view, got: %s", view)
	}

	// Should be at '+' prompt
	if m.prompt != "+" {
		t.Errorf("Expected prompt '+', got: %s", m.prompt)
	}
}

func TestScenarioCommaToggleAfterResult(t *testing.T) {
	m := New()

	// User calculates 1000 + 500 = 1500 (without commas)
	// Enter '1000'
	for _, r := range []rune{'1', '0', '0', '0'} {
		updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = updated.(Model)
	}
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	// Enter '+'
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'+'}})
	m = updated.(Model)

	// Enter '500'
	for _, r := range []rune{'5', '0', '0'} {
		updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = updated.(Model)
	}
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	// Should have result '1500' (no commas)
	view := m.View()
	if !strings.Contains(view, "= 1500") {
		t.Errorf("Expected '= 1500' in view, got: %s", view)
	}

	// User presses comma to toggle to show commas
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{','}})
	m = updated.(Model)

	// Should now show '= 1,500' (with commas)
	view = m.View()
	if !strings.Contains(view, "= 1,500") {
		t.Errorf("Expected '= 1,500' in view after first toggle, got: %s", view)
	}

	// User presses comma again to toggle back
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{','}})
	m = updated.(Model)

	// Should now show '= 1500' (no commas)
	view = m.View()
	if !strings.Contains(view, "= 1500") {
		t.Errorf("Expected '= 1500' in view after second toggle, got: %s", view)
	}
}

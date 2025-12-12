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

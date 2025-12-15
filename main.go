package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"calc/calculator"
)

func main() {
	p := tea.NewProgram(
		calculator.New(),
		tea.WithReportFocus(),
	)
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running calculator: %v\n", err)
		os.Exit(1)
	}
}

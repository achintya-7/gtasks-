package main

import (
	"fmt"
	"os"

	"github.com/achintya-7/gtasks+/ui"
	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	model := ui.InitModel()

	p := tea.NewProgram(
		model,
		tea.WithAltScreen(),       // Enable alt screen for full-screen TUI
		tea.WithMouseCellMotion(), // Enable mouse support
	)

	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running program: %v\n", err)
		os.Exit(1)
	}
}

package main

import (
	"fmt"
	"os"

	"github.com/adam/tidal-tui/internal/config"
	"github.com/adam/tidal-tui/internal/mopidy"
	"github.com/adam/tidal-tui/internal/tui"
	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	cfg := config.Load()

	client := mopidy.NewClient(cfg.MopidyURL)
	if err := client.Connect(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to connect to Mopidy at %s: %v\n", cfg.MopidyURL, err)
		fmt.Fprintf(os.Stderr, "Make sure Mopidy is running with HTTP enabled.\n")
		os.Exit(1)
	}
	defer client.Close()

	model := tui.NewModel(client)
	p := tea.NewProgram(model, tea.WithAltScreen(), tea.WithMouseCellMotion())

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

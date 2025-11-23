package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"teams-tui/auth"
	"teams-tui/config"
	"teams-tui/graph"
	"teams-tui/ui"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load config: %v\n", err)
		os.Exit(1)
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		fmt.Fprintf(os.Stderr, "Configuration error: %v\n", err)
		fmt.Fprintf(os.Stderr, "\nPlease set your Azure AD Client ID in the config file:\n")
		fmt.Fprintf(os.Stderr, "  %s\n", cfg.ConfigPath)
		fmt.Fprintf(os.Stderr, "\nOr set it via environment variable: TEAMS_TUI_CLIENT_ID\n")
		os.Exit(1)
	}

	// Create authenticator
	authenticator := auth.NewAuthenticator(cfg)

	// Create Graph API client
	client := graph.NewClient(authenticator)

	// Create UI model
	model := ui.NewModel(client)

	// Enable mouse support
	opts := []tea.ProgramOption{
		tea.WithMouseCellMotion(), // Enable mouse support
	}

	// Create and run program
	p := tea.NewProgram(model, opts...)
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running program: %v\n", err)
		os.Exit(1)
	}
}


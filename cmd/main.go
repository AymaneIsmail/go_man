package main

import (
	"fmt"
	"os"

	"github.com/AymaneIsmail/go_man/internal/model"
	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	m := model.New()

	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Erreur: %v\n", err)
		os.Exit(1)
	}
}

package main

import (
	"fmt"
	"ytdlp-wrapper/internal/tui"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	p := tea.NewProgram(tui.New())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error: %s", err)
	}
}

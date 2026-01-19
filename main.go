package main

import (
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var docStyle = lipgloss.NewStyle().Margin(1, 2)

type item struct {
	entry HostEntry
}

func (i item) Title() string {
	return i.entry.DisplayName()
}

func (i item) Description() string {
	desc := i.entry.Hostname
	if i.entry.User != "" {
		desc = i.entry.User + "@" + desc
	}
	if desc == "" {
		return "Source: " + i.entry.Source
	}
	return desc + " (" + i.entry.Source + ")"
}

func (i item) FilterValue() string {
	return i.entry.DisplayName() + " " + i.entry.Hostname
}

type model struct {
	list     list.Model
	choice   string
	quitting bool
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			m.quitting = true
			return m, tea.Quit
		}
		if msg.String() == "enter" {
			i, ok := m.list.SelectedItem().(item)
			if ok {
				m.choice = i.entry.Names[0]
				return m, tea.Quit
			}
		}
	case tea.WindowSizeMsg:
		h, v := docStyle.GetFrameSize()
		m.list.SetSize(msg.Width-h, msg.Height-v)
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m model) View() string {
	if m.choice != "" {
		return ""
	}
	if m.quitting {
		return ""
	}
	return docStyle.Render(m.list.View())
}

func main() {
	configPath := filepath.Join(os.Getenv("HOME"), ".ssh", "config")
	entries, err := parseSSHConfig(configPath, make(map[string]bool))
	if err != nil {
		fmt.Printf("Error parsing SSH config: %v\n", err)
		os.Exit(1)
	}

	if len(entries) == 0 {
		fmt.Println("No SSH hosts found in ~/.ssh/config or included files.")
		os.Exit(0)
	}

	items := make([]list.Item, len(entries))
	for i, entry := range entries {
		items[i] = item{entry: entry}
	}

	m := model{
		list: list.New(items, list.NewDefaultDelegate(), 0, 0),
	}
	m.list.Title = "SSH Connections"
	m.list.Styles.Title = lipgloss.NewStyle().
		Background(lipgloss.Color("62")).
		Foreground(lipgloss.Color("230")).
		Padding(0, 1)

	p := tea.NewProgram(m, tea.WithAltScreen())
	finalModel, err := p.Run()
	if err != nil {
		fmt.Printf("Error running program: %v\n", err)
		os.Exit(1)
	}

	if m, ok := finalModel.(model); ok && m.choice != "" {
		// Set iTerm2 badge to the hostname
		badge := base64.StdEncoding.EncodeToString([]byte(m.choice))
		fmt.Printf("\033]1337;SetBadgeFormat=%s\a", badge)

		// Clear screen before running ssh
		fmt.Print("\033[H\033[2J")
		fmt.Printf("Connecting to %s...\n", m.choice)

		c := exec.Command("ssh", m.choice)
		c.Stdin = os.Stdin
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr
		_ = c.Run()

		// Clear iTerm2 badge on exit
		fmt.Print("\033]1337;SetBadgeFormat=\a")
	}
}

package ui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type branchesLoadedMsg struct {
	branches []string
}

func (m AppModel) fetchBranchesCmd() tea.Cmd {
	return func() tea.Msg {
		branches, err := m.githubClient.GetBranches(m.repoInfo.Owner, m.repoInfo.Repo)
		if err != nil {
			return err
		}
		return branchesLoadedMsg{branches: branches}
	}
}

func (m AppModel) updateBranchLoading(msg tea.Msg) (AppModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "esc" || msg.String() == "b" {
			m.state = stateBrowser
			return m, nil
		}
	case branchesLoadedMsg:
		m.branchList = msg.branches
		m.branchCursor = 0
		
		for i, b := range m.branchList {
			if b == m.repoInfo.Branch || (m.repoInfo.Branch == "" && (b == "main" || b == "master")) {
				m.branchCursor = i
				break
			}
		}
		m.state = stateBranchSwitcher
		return m, nil
	case error:
		m.err = msg
		m.state = stateError
		return m, nil
	}
	return m, nil
}

func (m AppModel) updateBranchSwitcher(msg tea.Msg) (AppModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc", "q", "b":
			m.state = stateBrowser
			return m, nil
		case "up", "k":
			if m.branchCursor > 0 {
				m.branchCursor--
			}
		case "down", "j":
			if m.branchCursor < len(m.branchList)-1 {
				m.branchCursor++
			}
		case "enter":
			selectedBranch := m.branchList[m.branchCursor]
			if selectedBranch != m.repoInfo.Branch {
				m.repoInfo.Branch = selectedBranch
				m.state = stateLoading
				fetchCmd := func() tea.Msg {
					tree, err := m.githubClient.GetTree(m.repoInfo.Owner, m.repoInfo.Repo, selectedBranch, false)
					if err != nil {
						return err
					}
					return repoLoadedMsg{
						info: m.repoInfo,
						tree: tree,
					}
				}
				return m, tea.Batch(fetchCmd, m.spinner.Tick)
			} else {
				m.state = stateBrowser
				return m, nil
			}
		}
	}
	return m, nil
}

func (m AppModel) viewBranchSwitcher() string {
	mainColor := lipgloss.Color("#ffd700")

	headerStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#000000")).
		Background(mainColor).
		Bold(true).
		Padding(0, 1).
		Width(m.width)

	header := headerStyle.Render(fmt.Sprintf("Switch Branch for %s/%s", m.repoInfo.Owner, m.repoInfo.Repo))

	var rows []string
	if len(m.branchList) == 0 {
		rows = append(rows, "  (No branches found)")
	}

	for i, b := range m.branchList {
		cursor := "  "
		if m.branchCursor == i {
			cursor = "➤ "
		}
		
		marker := "  "
		if b == m.repoInfo.Branch || (m.repoInfo.Branch == "" && (b == "main" || b == "master")) {
			marker = "* "
		}

		rowStyle := lipgloss.NewStyle()
		if m.branchCursor == i {
			rowStyle = rowStyle.Foreground(mainColor).Bold(true)
		} else if marker == "* " {
			rowStyle = rowStyle.Foreground(lipgloss.Color("#00ff00"))
		} else {
			rowStyle = rowStyle.Foreground(lipgloss.Color("#cccccc"))
		}

		row := fmt.Sprintf("%s%s %s", cursor, marker, b)
		rows = append(rows, rowStyle.Render(row))
	}

	availableHeight := m.height - 4 
	
	start := 0
	end := len(rows)
	if len(rows) > availableHeight {
		if m.branchCursor >= availableHeight {
			start = m.branchCursor - availableHeight + 1
		}
		end = start + availableHeight
		if end > len(rows) {
			end = len(rows)
		}
	}
	
	visibleRows := rows[start:end]
	
	for len(visibleRows) < availableHeight {
		visibleRows = append(visibleRows, "")
	}

	content := lipgloss.JoinVertical(lipgloss.Left, visibleRows...)
	
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(mainColor).
		Padding(0, 1).
		Width(m.width - 2).
		Height(availableHeight).
		Render(content)

	helpStyle := lipgloss.NewStyle().
		Foreground(mainColor).
		Padding(0, 1).
		Width(m.width)

	helpText := "j/k: Nav • Enter: Select • b/Esc: Cancel"
	help := helpStyle.Render(helpText)

	return lipgloss.JoinVertical(lipgloss.Left, header, box, help)
}

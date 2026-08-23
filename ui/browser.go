package ui

import (
	"fmt"
	"ggrab/pkg/github"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type subTreeLoadedMsg struct {
	tree *github.Tree
	name string
}

func (m AppModel) updateBrowser(msg tea.Msg) (AppModel, tea.Cmd) {
	var cmd tea.Cmd

	if m.isSearching {
		switch msg := msg.(type) {
		case tea.KeyMsg:
			switch msg.String() {
			case "esc":
				m.isSearching = false
				m.searchInput.Blur()
				return m, nil
			case "enter":
				m.isSearching = false
				m.searchInput.Blur()

				return m, nil
			case "up":
				if m.cursor > 0 {
					m.cursor--
				}
				return m, nil
			case "down":
				if m.cursor < len(m.filteredTree)-1 {
					m.cursor++
				}
				return m, nil
			}
		}

		m.searchInput, cmd = m.searchInput.Update(msg)

		m.filteredTree = make([]github.TreeItem, 0)
		term := strings.ToLower(m.searchInput.Value())
		if term == "" {
			m.filteredTree = append(m.filteredTree, m.currentTree.Tree...)
		} else {
			for _, item := range m.currentTree.Tree {
				if strings.Contains(strings.ToLower(item.Path), term) {
					m.filteredTree = append(m.filteredTree, item)
				}
			}
		}

		if m.cursor >= len(m.filteredTree) {
			m.cursor = len(m.filteredTree) - 1
		}
		if m.cursor < 0 && len(m.filteredTree) > 0 {
			m.cursor = 0
		}

		return m, cmd
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc", "q":
			m.state = stateHome
			m.homeInput.Focus()
			return m, textinput.Blink
		case "/":
			m.isSearching = true
			m.searchInput.Focus()
			return m, textinput.Blink
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.filteredTree)-1 {
				m.cursor++
			}
		case "enter", "l", "right":
			if len(m.filteredTree) == 0 {
				return m, nil
			}
			selected := m.filteredTree[m.cursor]
			if selected.Type == "tree" {
				m.state = stateLoading
				return m, tea.Batch(m.fetchSubTree(selected.SHA, selected.Path), m.spinner.Tick)
			}
		case "backspace", "h", "left":
			if len(m.history) > 0 {
				lastIdx := len(m.history) - 1
				m.currentTree = m.history[lastIdx]
				m.history = m.history[:lastIdx]
				m.historyNames = m.historyNames[:len(m.historyNames)-1]
				m.filteredTree = append([]github.TreeItem{}, m.currentTree.Tree...)
				m.cursor = 0
				m.searchInput.SetValue("")
			}
		case " ":
			if len(m.filteredTree) > 0 {
				selected := m.filteredTree[m.cursor]
				fullPath := m.getFullPath(selected.Path)
				if _, ok := m.selected[fullPath]; ok {
					delete(m.selected, fullPath)
				} else {
					m.selected[fullPath] = selected
				}
			}
		case "a":
			if m.currentTree != nil {
				for _, item := range m.filteredTree {
					fullPath := m.getFullPath(item.Path)
					m.selected[fullPath] = item
				}
			}
		case "u":
			if m.currentTree != nil {
				for _, item := range m.filteredTree {
					fullPath := m.getFullPath(item.Path)
					delete(m.selected, fullPath)
				}
			}

		case "b":
			m.state = stateBranchLoading
			return m, tea.Batch(m.fetchBranchesCmd(), m.spinner.Tick)
		case "r":
			m.state = stateReleaseLoading
			return m, tea.Batch(m.fetchReleasesCmd(), m.spinner.Tick)
		case "f":
			branch := m.repoInfo.Branch
			if branch == "" {
				branch = "HEAD"
			}
			url := fmt.Sprintf("https://github.com/%s/%s/tree/%s", m.repoInfo.Owner, m.repoInfo.Repo, branch)
			
			// We can't import config if we haven't in browser, but we can return a cmd or just save it.
			// Let's create a saveBookmarkCmd in ui/browser.go or ui/app.go.
			return m, m.saveBookmarkCmd(m.repoInfo.Owner, m.repoInfo.Repo, url)
		case "d":
			if len(m.selected) > 0 {
				m.state = stateDownloading
				return m, m.startDownloadCmd()
			} else {
				m.notification = "No files selected!"
				return m, nil
			}
		case "p":
			if len(m.filteredTree) > 0 {
				selected := m.filteredTree[m.cursor]
				if selected.Type != "tree" {
					m.state = statePreviewLoading
					m.previewPath = m.getFullPath(selected.Path)
					
					branch := m.repoInfo.Branch
					if branch == "" {
						branch = "HEAD"
					}
					
					rawURL := fmt.Sprintf("https://raw.githubusercontent.com/%s/%s/%s/%s", m.repoInfo.Owner, m.repoInfo.Repo, branch, m.previewPath)
					return m, tea.Batch(m.fetchPreviewCmd(rawURL, selected.Path), m.spinner.Tick)
				}
				m.notification = "Cannot preview a folder."
				return m, nil
			}
		}

	case bookmarkSavedMsg:
		if msg.err != nil {
			m.notification = fmt.Sprintf("Failed to save bookmark: %v", msg.err)
		} else {
			m.bookmarks = msg.bookmarks
			m.notification = "Bookmark saved!"
		}
		return m, nil
	}
	return m, nil
}

func (m AppModel) fetchSubTree(sha, name string) tea.Cmd {
	return func() tea.Msg {
		tree, err := m.githubClient.GetTree(m.repoInfo.Owner, m.repoInfo.Repo, sha, false)
		if err != nil {
			return err
		}
		return subTreeLoadedMsg{
			tree: tree,
			name: name,
		}
	}
}

func (m AppModel) getFullPath(itemName string) string {
	var parts []string
	if len(m.historyNames) > 1 {
		parts = append(parts, m.historyNames[1:]...)
	}
	parts = append(parts, itemName)
	return strings.Join(parts, "/")
}

func (m AppModel) viewBrowser() string {
	if m.currentTree == nil {
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, "Loading...")
	}

	mainColor := lipgloss.Color("#ffd700")

	headerStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#000000")).
		Background(mainColor).
		Bold(true).
		Padding(0, 1).
		Width(m.width)

	header := headerStyle.Render(strings.Join(m.historyNames, " / "))

	var rows []string

	if len(m.filteredTree) == 0 {
		if m.isSearching {
			rows = append(rows, "  (No matches found)")
		} else {
			rows = append(rows, "  (Empty directory)")
		}
	}

	for i, item := range m.filteredTree {
		cursor := "  "
		if m.cursor == i {
			cursor = "➤ "
		}

		fullPath := m.getFullPath(item.Path)
		checked := "[ ]"
		if _, ok := m.selected[fullPath]; ok {
			checked = "[x]"
		}

		var icon string
		if m.useASCII {
			icon = "📄"
			if item.Type == "tree" {
				icon = "📁"
			}
		} else {
			icon = " "
			if item.Type == "tree" {
				icon = " "
			}
		}

		rowStyle := lipgloss.NewStyle()
		if m.cursor == i {
			rowStyle = rowStyle.Foreground(mainColor).Bold(true)
		} else {
			rowStyle = rowStyle.Foreground(lipgloss.Color("#cccccc"))
		}

		row := fmt.Sprintf("%s %s %s %s", cursor, checked, icon, item.Path)
		rows = append(rows, rowStyle.Render(row))
	}

	availableHeight := m.height - 4
	if m.isSearching {
		availableHeight--
	}

	start := 0
	end := len(rows)
	if len(rows) > availableHeight {
		if m.cursor >= availableHeight {
			start = m.cursor - availableHeight + 1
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

	if m.isSearching {
		searchStyle := lipgloss.NewStyle().Foreground(mainColor).Bold(true)
		searchBar := searchStyle.Render("Search: ") + m.searchInput.View()
		content = lipgloss.JoinVertical(lipgloss.Left, searchBar, "", content)
	}

	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(mainColor).
		Padding(0, 1).
		Width(m.width - 2).
		Height(availableHeight + 2).
		Render(content)

	helpStyle := lipgloss.NewStyle().
		Foreground(mainColor).
		Padding(0, 1).
		Width(m.width)

	helpText := "j/k: Nav • Space: Select • /: Search • b: Branch • r: Releases • f: Bookmark • d: Download • p: Preview • Esc: Quit"
	help := helpStyle.Render(helpText)

	if m.notification != "" {
		notifStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#000000")).
			Background(mainColor).
			Padding(0, 2).
			Bold(true)
		notifBox := notifStyle.Render(m.notification)
		help = helpStyle.Render(fmt.Sprintf("%-60s | %s", helpText, notifBox))
	}

	return lipgloss.JoinVertical(lipgloss.Left, header, box, help)
}

func (m AppModel) GetSelected() map[string]github.TreeItem {
	return m.selected
}

func (m AppModel) GetRepoInfo() *github.RepoInfo {
	return m.repoInfo
}

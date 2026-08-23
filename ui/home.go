package ui

import (
	"fmt"
	"ggrab/pkg/github"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type repoLoadedMsg struct {
	info *github.RepoInfo
	tree *github.Tree
}

func (m AppModel) updateHome(msg tea.Msg) (AppModel, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			return m, tea.Quit
		case "up":
			if !m.homeInput.Focused() {
				if m.bookmarkCursor > 0 {
					m.bookmarkCursor--
				} else {
					m.homeInput.Focus()
				}
			}
			return m, nil
		case "down":
			if m.homeInput.Focused() {
				if len(m.bookmarks) > 0 {
					m.homeInput.Blur()
					m.bookmarkCursor = 0
				}
			} else {
				if m.bookmarkCursor < len(m.bookmarks)-1 {
					m.bookmarkCursor++
				}
			}
			return m, nil
		case "enter":
			if m.homeInput.Focused() {
				val := m.homeInput.Value()
				if val != "" {
					m.state = stateLoading
					return m, tea.Batch(m.fetchRepo(val), m.spinner.Tick)
				}
			} else {
				if len(m.bookmarks) > 0 {
					b := m.bookmarks[m.bookmarkCursor]
					m.state = stateLoading
					return m, tea.Batch(m.fetchRepo(b.URL), m.spinner.Tick)
				}
			}
		}
	}

	m.homeInput, cmd = m.homeInput.Update(msg)
	return m, cmd
}

const asciiArt = `
 ██████   ██████  ██████   █████  ██████  
██       ██       ██   ██ ██   ██ ██   ██ 
██   ███ ██   ███ ██████  ███████ ██████  
██    ██ ██    ██ ██   ██ ██   ██ ██   ██ 
 ██████   ██████  ██   ██ ██   ██ ██████  
`

func (m AppModel) viewHome() string {

	mainColor := lipgloss.Color("#ffd700")

	titleStyle := lipgloss.NewStyle().
		Foreground(mainColor).
		Bold(true).
		Align(lipgloss.Center)

	descStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#cccccc")).
		Italic(true).
		Align(lipgloss.Center).
		MarginBottom(2)

	inputStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(mainColor).
		Padding(1, 2).
		Width(60)

	listStyle := lipgloss.NewStyle().
		MarginTop(2)

	helpStyle := lipgloss.NewStyle().
		Foreground(mainColor).
		MarginTop(2).
		Align(lipgloss.Center)

	title := titleStyle.Render(asciiArt)
	desc := descStyle.Render("Download any file or folder from GitHub. No full clones. Just what you need.")

	var input string
	if m.homeInput.Focused() {
		input = inputStyle.BorderForeground(mainColor).Render(
			lipgloss.JoinVertical(lipgloss.Left,
				lipgloss.NewStyle().Foreground(mainColor).Bold(true).Render("Enter GitHub URL"),
				m.homeInput.View(),
			),
		)
	} else {
		input = inputStyle.BorderForeground(lipgloss.Color("#555555")).Render(
			lipgloss.JoinVertical(lipgloss.Left,
				lipgloss.NewStyle().Foreground(lipgloss.Color("#aaaaaa")).Render("Enter GitHub URL"),
				m.homeInput.View(),
			),
		)
	}

	var lists []string
	if len(m.bookmarks) > 0 {
		lists = append(lists, lipgloss.NewStyle().Foreground(lipgloss.Color("#888888")).Render("Bookmarks:"))
		for i, b := range m.bookmarks {
			cursor := "  "
			if !m.homeInput.Focused() && m.bookmarkCursor == i {
				cursor = "➤ "
			}

			rowStyle := lipgloss.NewStyle()
			if !m.homeInput.Focused() && m.bookmarkCursor == i {
				rowStyle = rowStyle.Foreground(mainColor).Bold(true)
			} else {
				rowStyle = rowStyle.Foreground(lipgloss.Color("#cccccc"))
			}

			lists = append(lists, rowStyle.Render(fmt.Sprintf("%s%s/%s", cursor, b.Owner, b.Repo)))
		}
	} else {
		lists = append(lists, lipgloss.NewStyle().Foreground(lipgloss.Color("#888888")).Render("Examples:"))
		lists = append(lists, "  1. https://github.com/charmbracelet/bubbletea")
		lists = append(lists, "  2. https://github.com/torvalds/linux/tree/master/kernel")
	}

	bookmarks := listStyle.Render(lipgloss.JoinVertical(lipgloss.Left, lists...))

	help := helpStyle.Render("Enter - Start  |  Up/Down - Navigate  |  ESC - Quit")

	var content string
	if m.notification != "" {
		notifStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#000000")).
			Background(mainColor).
			Padding(0, 1).
			MarginTop(1).
			Bold(true).
			Align(lipgloss.Center)
		notif := notifStyle.Render(m.notification)
		content = lipgloss.JoinVertical(lipgloss.Center, title, desc, input, bookmarks, help, notif)
	} else {
		content = lipgloss.JoinVertical(lipgloss.Center, title, desc, input, bookmarks, help)
	}

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, content)
}

func (m AppModel) fetchRepo(url string) tea.Cmd {
	return func() tea.Msg {
		info, err := github.ParseURL(url)
		if err != nil {
			return err
		}

		branch := info.Branch
		if branch == "" {
			branch = "HEAD"
		}

		tree, err := m.githubClient.GetTree(info.Owner, info.Repo, branch, false)
		if err != nil {
			return err
		}

		return repoLoadedMsg{
			info: info,
			tree: tree,
		}
	}
}

func (m AppModel) updateLoading(msg tea.Msg) (AppModel, tea.Cmd) {
	switch msg := msg.(type) {
	case repoLoadedMsg:
		m.repoInfo = msg.info
		m.currentTree = msg.tree
		m.history = []*github.Tree{}
		m.historyNames = []string{fmt.Sprintf("%s/%s", msg.info.Owner, msg.info.Repo)}
		m.filteredTree = append([]github.TreeItem{}, m.currentTree.Tree...)
		m.cursor = 0
		m.state = stateBrowser
		m.isSearching = false
		if m.searchInput.Value() != "" {
			m.searchInput.SetValue("")
		}
		m.notification = "Repository Loaded!"
		return m, nil
	case subTreeLoadedMsg:
		m.history = append(m.history, m.currentTree)
		m.historyNames = append(m.historyNames, msg.name)
		m.currentTree = msg.tree
		m.filteredTree = append([]github.TreeItem{}, m.currentTree.Tree...)
		m.cursor = 0
		m.state = stateBrowser
		m.isSearching = false
		if m.searchInput.Value() != "" {
			m.searchInput.SetValue("")
		}
		return m, nil
	case error:
		m.err = msg
		m.state = stateError
		return m, nil
	}
	return m, nil
}

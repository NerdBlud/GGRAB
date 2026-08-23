package ui

import (
	"fmt"
	
	"ggrab/pkg/download"
	"ggrab/pkg/github"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type downloadStartMsg chan download.Progress
type downloadProgressMsg download.Progress
type downloadCompleteMsg struct{}

func (m AppModel) startDownloadCmd() tea.Cmd {
	return func() tea.Msg {
		branch := m.repoInfo.Branch
		if branch == "" {
			branch = "HEAD"
		}

		var items []download.DownloadItem
		for path, item := range m.selected {
			if item.Type == "tree" {
				continue
			}
			
			rawURL := fmt.Sprintf("https://raw.githubusercontent.com/%s/%s/%s/%s", m.repoInfo.Owner, m.repoInfo.Repo, branch, path)
			
			items = append(items, download.DownloadItem{
				RawURL:   rawURL,
				SavePath: path,
			})
		}
		
		if len(items) == 0 {
			return downloadCompleteMsg{}
		}

		ch := make(chan download.Progress)
		mgr := download.NewManager(5)
		
		go mgr.Download(items, m.token, ch)
		
		return downloadStartMsg(ch)
	}
}

func waitForProgress(ch chan download.Progress) tea.Cmd {
	return func() tea.Msg {
		msg, ok := <-ch
		if !ok {
			return downloadCompleteMsg{}
		}
		return downloadProgressMsg(msg)
	}
}

func (m AppModel) updateDownloading(msg tea.Msg) (AppModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.downloadComplete && (msg.String() == "esc" || msg.String() == "enter" || msg.String() == "q") {
			m.state = stateHome
			m.homeInput.Focus()
			m.selected = make(map[string]github.TreeItem) // clear selection
			m.notification = "Download finished successfully!"
			if len(m.downloadErrors) > 0 {
				m.notification = fmt.Sprintf("Finished with %d errors.", len(m.downloadErrors))
			}
			return m, textinput.Blink
		}
	case downloadStartMsg:
		m.downloadTotal = len(m.selected) // approximation
		m.downloadDone = 0
		m.downloadComplete = false
		m.downloadErrors = nil
		m.downloadChan = msg
		return m, tea.Batch(m.spinner.Tick, waitForProgress(m.downloadChan))
	case downloadProgressMsg:
		m.downloadDone++
		m.downloadLastFile = msg.Item.SavePath
		if msg.Error != nil {
			m.downloadErrors = append(m.downloadErrors, msg.Error)
		}
		return m, waitForProgress(m.downloadChan)
	case downloadCompleteMsg:
		m.downloadComplete = true
		return m, nil
	}
	return m, nil
}

func (m AppModel) viewDownloading() string {
	mainColor := lipgloss.Color("#ffd700")

	titleStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#000000")).
		Background(mainColor).
		Bold(true).
		Padding(0, 1)

	var content string
	
	if m.downloadComplete {
		content = lipgloss.JoinVertical(lipgloss.Center,
			titleStyle.Render("Download Complete"),
			"",
			fmt.Sprintf("Successfully downloaded %d files.", m.downloadDone-len(m.downloadErrors)),
			fmt.Sprintf("Errors: %d", len(m.downloadErrors)),
			"",
			lipgloss.NewStyle().Foreground(lipgloss.Color("#aaaaaa")).Render("Press Enter to return"),
		)
	} else {
		percent := 0.0
		if m.downloadTotal > 0 {
			percent = float64(m.downloadDone) / float64(m.downloadTotal) * 100
		}
		
		content = lipgloss.JoinVertical(lipgloss.Center,
			titleStyle.Render("Downloading..."),
			"",
			fmt.Sprintf("%s Fetching files...", m.spinner.View()),
			"",
			fmt.Sprintf("Progress: %d / %d (%.1f%%)", m.downloadDone, m.downloadTotal, percent),
			fmt.Sprintf("Current: %s", m.downloadLastFile),
		)
	}

	if len(m.downloadErrors) > 0 {
		errStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#ff0000")).MarginTop(1)
		content = lipgloss.JoinVertical(lipgloss.Left, content, errStyle.Render(fmt.Sprintf("Encountered %d errors.", len(m.downloadErrors))))
	}

	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(mainColor).
		Padding(1, 2).
		Render(content)

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}

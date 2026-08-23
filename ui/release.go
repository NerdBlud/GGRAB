package ui

import (
	"fmt"
	"strings"
	"time"

	"ggrab/pkg/download"
	"ggrab/pkg/github"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type releasesLoadedMsg struct {
	releases []github.Release
}

func (m AppModel) fetchReleasesCmd() tea.Cmd {
	return func() tea.Msg {
		releases, err := m.githubClient.GetReleases(m.repoInfo.Owner, m.repoInfo.Repo)
		if err != nil {
			return err
		}
		return releasesLoadedMsg{releases: releases}
	}
}

func (m AppModel) updateReleaseLoading(msg tea.Msg) (AppModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "esc" || msg.String() == "r" {
			m.state = stateBrowser
			return m, nil
		}
	case releasesLoadedMsg:
		m.releaseList = msg.releases
		m.releaseCursor = 0
		m.state = stateReleases
		return m, nil
	case error:
		m.err = msg
		m.state = stateError
		return m, nil
	}
	return m, nil
}

func (m AppModel) updateReleases(msg tea.Msg) (AppModel, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc", "q", "r":
			m.state = stateBrowser
			return m, nil
		case "up", "k":
			if m.releaseCursor > 0 {
				m.releaseCursor--
			}
		case "down", "j":
			if m.releaseCursor < len(m.releaseList)-1 {
				m.releaseCursor++
			}
		case "enter":
			if len(m.releaseList) > 0 {
				m.selectedRelease = &m.releaseList[m.releaseCursor]
				m.releaseAssetCursor = 0
				m.state = stateReleaseAssets
			}
		}
	}
	
	// Ensure viewport handles scrolling if we add it
	return m, cmd
}

func (m AppModel) viewReleases() string {
	mainColor := lipgloss.Color("#ffd700")

	headerStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#000000")).
		Background(mainColor).
		Bold(true).
		Padding(0, 1).
		Width(m.width)

	header := headerStyle.Render(fmt.Sprintf("Releases for %s/%s", m.repoInfo.Owner, m.repoInfo.Repo))

	var rows []string
	if len(m.releaseList) == 0 {
		rows = append(rows, "  (No releases found)")
	}

	for i, r := range m.releaseList {
		cursor := "  "
		if m.releaseCursor == i {
			cursor = "➤ "
		}

		rowStyle := lipgloss.NewStyle()
		if m.releaseCursor == i {
			rowStyle = rowStyle.Foreground(mainColor).Bold(true)
		} else {
			rowStyle = rowStyle.Foreground(lipgloss.Color("#cccccc"))
		}
		
		date := ""
		if t, err := time.Parse(time.RFC3339, r.PublishedAt); err == nil {
			date = t.Format("2006-01-02")
		}

		row := fmt.Sprintf("%s%s (%s) - %d assets", cursor, r.TagName, date, len(r.Assets))
		rows = append(rows, rowStyle.Render(row))
	}

	availableHeight := m.height - 4 
	start := 0
	end := len(rows)
	if len(rows) > availableHeight {
		if m.releaseCursor >= availableHeight {
			start = m.releaseCursor - availableHeight + 1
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

	help := helpStyle.Render("j/k: Nav • Enter: View Assets • r/Esc: Close")

	return lipgloss.JoinVertical(lipgloss.Left, header, box, help)
}

func (m AppModel) updateReleaseAssets(msg tea.Msg) (AppModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc", "q", "h", "left":
			m.state = stateReleases
			return m, nil
		case "up", "k":
			if m.releaseAssetCursor > 0 {
				m.releaseAssetCursor--
			}
		case "down", "j":
			if m.releaseAssetCursor < len(m.selectedRelease.Assets)-1 {
				m.releaseAssetCursor++
			}
		case "enter", "d":
			if len(m.selectedRelease.Assets) > 0 {
				asset := m.selectedRelease.Assets[m.releaseAssetCursor]
				
				// Clear selection and select just this asset for downloading
				m.selected = make(map[string]github.TreeItem)
				
				// Fake a tree item just to trigger startDownloadCmd properly, or download directly.
				// Wait, startDownloadCmd iterates over m.selected and uses raw.githubusercontent!
				// But release assets have their own BrowserDownloadURL! 
				// We need a separate download start for release assets.
				m.state = stateDownloading
				return m, m.startReleaseAssetDownloadCmd(asset)
			}
		}
	}
	return m, nil
}

func (m AppModel) startReleaseAssetDownloadCmd(asset github.ReleaseAsset) tea.Cmd {
	return func() tea.Msg {
		items := []download.DownloadItem{
			{
				RawURL:   asset.BrowserDownloadURL,
				SavePath: asset.Name,
			},
		}

		ch := make(chan download.Progress)
		mgr := download.NewManager(1)
		
		go mgr.Download(items, m.token, ch)
		
		return downloadStartMsg(ch)
	}
}

func (m AppModel) viewReleaseAssets() string {
	mainColor := lipgloss.Color("#ffd700")

	headerStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#000000")).
		Background(mainColor).
		Bold(true).
		Padding(0, 1).
		Width(m.width)

	header := headerStyle.Render(fmt.Sprintf("Assets for Release %s", m.selectedRelease.TagName))

	var rows []string
	if len(m.selectedRelease.Assets) == 0 {
		rows = append(rows, "  (No assets found. Source code zip only)")
	}

	for i, asset := range m.selectedRelease.Assets {
		cursor := "  "
		if m.releaseAssetCursor == i {
			cursor = "➤ "
		}

		rowStyle := lipgloss.NewStyle()
		if m.releaseAssetCursor == i {
			rowStyle = rowStyle.Foreground(mainColor).Bold(true)
		} else {
			rowStyle = rowStyle.Foreground(lipgloss.Color("#cccccc"))
		}

		sizeMB := float64(asset.Size) / 1024.0 / 1024.0
		row := fmt.Sprintf("%s%s (%.2f MB)", cursor, asset.Name, sizeMB)
		rows = append(rows, rowStyle.Render(row))
	}

	// Notes panel
	notesBox := ""
	if m.selectedRelease.Body != "" {
		notesStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#aaaaaa")).
			Border(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color("#444444")).
			Padding(0, 1).
			Width(m.width - 4)
			
		// Take first few lines of body
		lines := strings.Split(m.selectedRelease.Body, "\n")
		if len(lines) > 10 {
			lines = lines[:10]
			lines = append(lines, "...")
		}
		notesBox = notesStyle.Render(strings.Join(lines, "\n"))
	}

	availableHeight := m.height - 4
	if notesBox != "" {
		availableHeight -= lipgloss.Height(notesBox)
	}
	
	start := 0
	end := len(rows)
	if len(rows) > availableHeight {
		if m.releaseAssetCursor >= availableHeight {
			start = m.releaseAssetCursor - availableHeight + 1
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
	if notesBox != "" {
		content = lipgloss.JoinVertical(lipgloss.Left, content, "", notesBox)
	}
	
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(mainColor).
		Padding(0, 1).
		Width(m.width - 2).
		Height(m.height - 4).
		Render(content)

	helpStyle := lipgloss.NewStyle().
		Foreground(mainColor).
		Padding(0, 1).
		Width(m.width)

	help := helpStyle.Render("j/k: Nav • Enter/d: Download • h/Esc: Back")

	return lipgloss.JoinVertical(lipgloss.Left, header, box, help)
}

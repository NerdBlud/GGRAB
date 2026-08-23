package ui

import (
	"bytes"
	"fmt"
	"io"
	"net/http"

	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/quick"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type previewLoadedMsg struct {
	content string
}

func (m AppModel) fetchPreviewCmd(rawURL, filename string) tea.Cmd {
	return func() tea.Msg {
		req, err := http.NewRequest("GET", rawURL, nil)
		if err != nil {
			return err
		}
		if m.token != "" {
			req.Header.Set("Authorization", "token "+m.token)
		}

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("failed to fetch file: %s", resp.Status)
		}

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return err
		}

		// Try to highlight
		var highlighted bytes.Buffer
		lexer := lexers.Match(filename)
		if lexer == nil {
			lexer = lexers.Fallback
		}
		
		err = quick.Highlight(&highlighted, string(body), lexer.Config().Name, "terminal256", "dracula")
		if err != nil {
			// fallback to plain text
			return previewLoadedMsg{content: string(body)}
		}

		return previewLoadedMsg{content: highlighted.String()}
	}
}

func (m AppModel) updatePreviewLoading(msg tea.Msg) (AppModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "esc" || msg.String() == "p" {
			m.state = stateBrowser
			return m, nil
		}
	case previewLoadedMsg:
		m.previewContent = msg.content
		m.previewViewport.SetContent(m.previewContent)
		m.previewViewport.YPosition = 0
		m.state = statePreview
		return m, nil
	case error:
		m.err = msg
		m.state = stateError
		return m, nil
	}
	return m, nil
}

func (m AppModel) updatePreview(msg tea.Msg) (AppModel, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc", "p", "q":
			m.state = stateBrowser
			return m, nil
		}
	}

	m.previewViewport, cmd = m.previewViewport.Update(msg)
	return m, cmd
}

func (m AppModel) viewPreview() string {
	mainColor := lipgloss.Color("#ffd700")

	headerStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#000000")).
		Background(mainColor).
		Bold(true).
		Padding(0, 1).
		Width(m.width)

	header := headerStyle.Render("Preview: " + m.previewPath)

	availableHeight := m.height - 2 // header + footer
	m.previewViewport.Width = m.width
	m.previewViewport.Height = availableHeight

	box := m.previewViewport.View()

	helpStyle := lipgloss.NewStyle().
		Foreground(mainColor).
		Padding(0, 1).
		Width(m.width)

	help := helpStyle.Render("j/k/up/down: Scroll • p/Esc: Close Preview")

	return lipgloss.JoinVertical(lipgloss.Left, header, box, help)
}

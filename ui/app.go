package ui

import (
	"fmt"
	"ggrab/pkg/config"
	"ggrab/pkg/download"
	"ggrab/pkg/github"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type sessionState int

const (
	stateHome sessionState = iota
	stateLoading
	stateBrowser
	stateDownloading
	statePreviewLoading
	statePreview
	stateBranchLoading
	stateBranchSwitcher
	stateReleaseLoading
	stateReleases
	stateReleaseAssets
	stateError
)

type AppModel struct {
	state        sessionState
	homeInput    textinput.Model
	githubClient *github.Client
	token        string

	err    error
	width  int
	height int
	
	// Home state
	bookmarks      []config.Bookmark
	bookmarkCursor int

	// Browser state
	repoInfo     *github.RepoInfo
	currentTree  *github.Tree
	history      []*github.Tree
	historyNames []string
	cursor       int
	selected     map[string]github.TreeItem

	// Browser Search
	isSearching  bool
	searchInput  textinput.Model
	filteredTree []github.TreeItem

	// Global Spinner
	spinner spinner.Model

	// Download state
	downloadTotal    int
	downloadDone     int
	downloadLastFile string
	downloadComplete bool
	downloadErrors   []error
	downloadChan     chan download.Progress

	// Preview state
	previewViewport viewport.Model
	previewPath     string
	previewContent  string

	// Branch state
	branchList   []string
	branchCursor int

	// Release state
	releaseList        []github.Release
	releaseCursor      int
	releaseAssetCursor int
	selectedRelease    *github.Release
	releaseViewport    viewport.Model

	// UI Settings
	useASCII     bool
	notification string
}

func InitialModel(token string) AppModel {
	ti := textinput.New()
	ti.Placeholder = "https://github.com/owner/repo"
	ti.Focus()
	ti.CharLimit = 256
	ti.Width = 60

	si := textinput.New()
	si.Placeholder = "Search files..."
	si.CharLimit = 100
	si.Width = 40

	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("#ffd700"))

	vp := viewport.New(80, 20)
	vp.Style = lipgloss.NewStyle().Padding(0, 1)

	vp2 := viewport.New(80, 20)
	vp2.Style = lipgloss.NewStyle().Padding(0, 1)
	
	bms, _ := config.LoadBookmarks()

	return AppModel{
		state:           stateHome,
		homeInput:       ti,
		bookmarks:       bms,
		searchInput:     si,
		spinner:         sp,
		previewViewport: vp,
		releaseViewport: vp2,
		githubClient:    github.NewClient(token),
		token:           token,
		selected:        make(map[string]github.TreeItem),
		useASCII:        true,
	}
}

type bookmarkSavedMsg struct {
	err       error
	bookmarks []config.Bookmark
}

func (m AppModel) saveBookmarkCmd(owner, repo, url string) tea.Cmd {
	return func() tea.Msg {
		err := config.SaveBookmark(owner, repo, url)
		if err != nil {
			return bookmarkSavedMsg{err: err}
		}
		bms, _ := config.LoadBookmarks()
		return bookmarkSavedMsg{bookmarks: bms}
	}
}

type clearNotificationMsg struct{}

func clearNotification() tea.Cmd {
	return nil
}

func (m AppModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	if _, ok := msg.(tea.KeyMsg); ok {
		m.notification = ""
	}

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "i":
			m.useASCII = !m.useASCII
			m.notification = "Toggled icons"

		}
	case error:
		m.err = msg
		m.state = stateError
		return m, nil
	}

	var cmd tea.Cmd
	var spinnerCmd tea.Cmd
	if _, ok := msg.(spinner.TickMsg); ok {
		m.spinner, spinnerCmd = m.spinner.Update(msg)
	}

	switch m.state {
	case stateHome:
		m, cmd = m.updateHome(msg)
	case stateLoading:
		m, cmd = m.updateLoading(msg)
	case stateBrowser:
		m, cmd = m.updateBrowser(msg)
	case stateDownloading:
		m, cmd = m.updateDownloading(msg)
	case statePreviewLoading:
		m, cmd = m.updatePreviewLoading(msg)
	case statePreview:
		m, cmd = m.updatePreview(msg)
	case stateBranchLoading:
		m, cmd = m.updateBranchLoading(msg)
	case stateBranchSwitcher:
		m, cmd = m.updateBranchSwitcher(msg)
	case stateReleaseLoading:
		m, cmd = m.updateReleaseLoading(msg)
	case stateReleases:
		m, cmd = m.updateReleases(msg)
	case stateReleaseAssets:
		m, cmd = m.updateReleaseAssets(msg)
	case stateError:
		m, cmd = m.updateError(msg)
	}
	return m, tea.Batch(cmd, spinnerCmd)
}

func (m AppModel) View() string {
	if m.width == 0 {
		return "Initializing..."
	}

	var content string
	switch m.state {
	case stateHome:
		content = m.viewHome()
	case stateLoading:
		content = fmt.Sprintf("\n\n  %s Loading repository...", m.spinner.View())
	case stateBrowser:
		content = m.viewBrowser()
	case stateDownloading:
		content = m.viewDownloading()
	case statePreviewLoading:
		content = fmt.Sprintf("\n\n  %s Fetching file preview...", m.spinner.View())
	case statePreview:
		content = m.viewPreview()
	case stateBranchLoading:
		content = fmt.Sprintf("\n\n  %s Fetching branches...", m.spinner.View())
	case stateBranchSwitcher:
		content = m.viewBranchSwitcher()
	case stateReleaseLoading:
		content = fmt.Sprintf("\n\n  %s Fetching releases...", m.spinner.View())
	case stateReleases:
		content = m.viewReleases()
	case stateReleaseAssets:
		content = m.viewReleaseAssets()
	case stateError:
		content = fmt.Sprintf("\n\n  Error: %v\n\n  Press Esc to return home.", m.err)
	}
	return content
}

func (m AppModel) updateError(msg tea.Msg) (AppModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "esc" {
			m.state = stateHome
			m.err = nil
			return m, textinput.Blink
		}
	}
	return m, nil
}

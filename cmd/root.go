package cmd

import (
	"os"

	"ggrab/ui"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "ggrab [url]",
	Short: "A streamlined TUI for cherry-picking files from Git forges",
	Long: `ggrab provides a streamlined command-line interface for cherry-picking specific 
files or folders from supported Git forges. Focused on speed and ease of use, 
it offers a beautiful TUI that lets you grab exactly what you need without 
the wait times of a full git clone.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		m := ui.InitialModel(tokenFlag)

		p := tea.NewProgram(m, tea.WithAltScreen())

		_, err := p.Run()
		if err != nil {
			return err
		}

		return nil
	},
}

var (
	cwdFlag      bool
	noFolderFlag bool
	tokenFlag    string
)

func init() {
	rootCmd.PersistentFlags().BoolVar(&cwdFlag, "cwd", false, "Forces download to the current working directory.")
	rootCmd.PersistentFlags().BoolVar(&noFolderFlag, "no-folder", false, "Downloads files directly without creating a subfolder for the repo.")
	rootCmd.PersistentFlags().StringVar(&tokenFlag, "token", "", "Use a specific GitHub token for this run (doesn't save to settings). auto/gh uses gh auth token at runtime.")
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

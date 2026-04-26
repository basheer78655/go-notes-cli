package cmd

import (
	"fmt"

	"github.com/basheer/go-notes-cli/tui"
	"github.com/spf13/cobra"
)

// listCmd represents the list command
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all notes",
	Long:  `Displays an interactive list of all your notes. You can select a note to open it.`,
	Run: func(cmd *cobra.Command, args []string) {
		err := tui.RunListTUI()
		if err != nil {
			fmt.Printf("Error: %v\n", err)
		}
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}

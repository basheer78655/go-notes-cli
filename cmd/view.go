package cmd

import (
	"fmt"

	"github.com/basheer/go-notes-cli/storage"
	"github.com/spf13/cobra"
)

// viewCmd represents the view command
var viewCmd = &cobra.Command{
	Use:   "view [title]",
	Short: "View the content of a note",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		title := args[0]
		content, err := storage.ReadNote(title)
		if err != nil {
			fmt.Printf("Error reading note '%s': %v\n", title, err)
			return
		}
		fmt.Printf("--- %s ---\n%s\n", title, content)
	},
}

func init() {
	rootCmd.AddCommand(viewCmd)
}

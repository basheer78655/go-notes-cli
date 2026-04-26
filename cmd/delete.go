package cmd

import (
	"fmt"

	"github.com/basheer/go-notes-cli/storage"
	"github.com/spf13/cobra"
)

// deleteCmd represents the delete command
var deleteCmd = &cobra.Command{
	Use:   "delete [title]",
	Short: "Delete a note",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		title := args[0]
		err := storage.DeleteNote(title)
		if err != nil {
			fmt.Printf("Error deleting note '%s': %v\n", title, err)
			return
		}
		fmt.Printf("Note '%s' deleted successfully.\n", title)
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)
}


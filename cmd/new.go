package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/basheer/go-notes-cli/storage"
	"github.com/spf13/cobra"
)

// newCmd represents the new command
var newCmd = &cobra.Command{
	Use:   "new [title]",
	Short: "Create a new note",
	Long:  `Create a new note and open it in your default editor.`, 
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		title := args[0]
		dir, err := storage.GetStorageDir()
		if err != nil {
			fmt.Printf("Error getting storage dir: %v\n", err)
			return
		}

		filename := strings.ReplaceAll(title, " ", "_") + ".md"
		path := filepath.Join(dir, filename)

		// Create file if it doesn't exist
		if _, err := os.Stat(path); os.IsNotExist(err) {
			err = os.WriteFile(path, []byte(fmt.Sprintf("# %s\n\n", title)), 0644)
			if err != nil {
				fmt.Printf("Error creating note: %v\n", err)
				return
			}
		}

		editor := os.Getenv("EDITOR")
		if editor == "" {
			editor = "nano" // Fallback
		}

		c := exec.Command(editor, path)
		c.Stdin = os.Stdin
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr

		if err := c.Run(); err != nil {
			fmt.Printf("Error opening editor: %v\n", err)
		} else {
			fmt.Printf("Note '%s' saved.\n", title)
		}
	},
}

func init() {
	rootCmd.AddCommand(newCmd)
}

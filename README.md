# go-notes-cli

A simple, fast, and beautiful CLI and TUI (Text User Interface) for managing your markdown notes right from the terminal. Built with Go, Cobra, and Bubbletea.

## Features

- **TUI Note Explorer:** Interactive list interface to quickly find and open your notes.
- **Local Markdown Storage:** Notes are saved as plain `.md` files in `~/.local/share/go-notes-cli/`.
- **System Integration:** Automatically uses your system's default `$EDITOR` (e.g., Nano, Vim, Neovim) for writing and editing.
- **Fast:** Compiled to a single, lightweight binary.

## Installation

### From Source (Requires Go)

1. Clone the repository:
   ```bash
   git clone https://github.com/basheer78655/go-notes-cli.git
   ```
2. Navigate into the directory:
   ```bash
   cd go-notes-cli
   ```
3. Build the binary:
   ```bash
   go build -o notes main.go
   ```
4. (Optional) Move it to your path to use it from anywhere:
   ```bash
   sudo mv notes /usr/local/bin/notes
   ```

## Usage

### Create a new note
Opens your default editor to write a new markdown file.
```bash
notes new "My Meeting Notes"
```

### List all notes (TUI)
Opens the interactive interface. Use the Arrow Keys or `j/k` to navigate, and press `Enter` to edit a note.
```bash
notes list
```

### View a note directly
Prints the content of the note directly to your terminal screen.
```bash
notes view "My Meeting Notes"
```

### Delete a note
```bash
notes delete "My Meeting Notes"
```

## Dependencies

This project is built using:
- [Cobra](https://github.com/spf13/cobra) for the CLI structure.
- [Bubbletea](https://github.com/charmbracelet/bubbletea) for the Text User Interface.
- [Bubbles](https://github.com/charmbracelet/bubbles) for the interactive list component.
- [Lipgloss](https://github.com/charmbracelet/lipgloss) for terminal styling.

# SSH Menu

A beautiful, interactive terminal UI for navigating and connecting to your SSH hosts. Built with Go and [Bubble Tea](https://github.com/charmbracelet/bubbletea).

## Features

- 🔍 **Searchable Menu**: Quickly filter through hundreds of hosts with fuzzy matching.
- recursive **Include Support**: Automatically parses `Include` directives in `~/.ssh/config`, including wildcards and nested directories.
- 🎨 **Modern UI**: Clean and intuitive interface powered by Charm's Lip Gloss.
- 🚀 **Seamless Execution**: Launches your SSH session immediately upon selection.
- 🔄 **Cycle Protection**: Safely handles circular SSH configuration includes.

## Installation

### From Source

Ensure you have [Go](https://go.dev/dl/) installed (version 1.21 or later).

1. Clone the repository:
   ```bash
   git clone https://github.com/a-sanandres/sshmenu.git
   cd sshmenu
   ```

2. Build the binary:
   ```bash
   go build -o sshmenu .
   ```

3. Move it to your path:
   ```bash
   sudo mv sshmenu /usr/local/bin/
   ```

## Usage

Simply run the command from any terminal:

```bash
sshmenu
```

- **Up/Down or j/k**: Navigate the list.
- **/**: Start searching/filtering hosts.
- **Enter**: Connect to the selected host.
- **Ctrl+C**: Quit.

## Configuration

`sshmenu` reads your standard SSH configuration files. It looks for:
1. `~/.ssh/config`
2. Any files included via the `Include` directive (e.g., `Include ~/.ssh/conf.d/*`).

Example `~/.ssh/config` entry:
```ssh
Host my-server
    HostName 1.2.3.4
    User ubuntu
    IdentityFile ~/.ssh/id_rsa
```

## License

[MIT](LICENSE)

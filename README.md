# 🍒 Cherry Cherry

> **Professional TUI assistant for cherry-picking your GitLab commits**

Modern interactive command-line interface to easily search and manage your GitLab cherry-picks.

```
 ██████╗██╗  ██╗███████╗██████╗ ██████╗ ██╗   ██╗
██╔════╝██║  ██║██╔════╝██╔══██╗██╔══██╗╚██╗ ██╔╝
██║     ███████║█████╗  ██████╔╝██████╔╝ ╚████╔╝
██║     ██╔══██║██╔══╝  ██╔══██╗██╔══██╗  ╚██╔╝
╚██████╗██║  ██║███████╗██║  ██║██║  ██║   ██║
 ╚═════╝╚═╝  ╚═╝╚══════╝╚═╝  ╚═╝╚═╝  ╚═╝   ╚═╝

 ██████╗██╗  ██╗███████╗██████╗ ██████╗ ██╗   ██╗
██╔════╝██║  ██║██╔════╝██╔══██╗██╔══██╗╚██╗ ██╔╝
██║     ███████║█████╗  ██████╔╝██████╔╝ ╚████╔╝
██║     ██╔══██║██╔══╝  ██╔══██╗██╔══██╗  ╚██╔╝
╚██████╗██║  ██║███████╗██║  ██║██║  ██║   ██║
 ╚═════╝╚═╝  ╚═╝╚══════╝╚═╝  ╚═╝╚═╝  ╚═╝   ╚═╝
```

> [!IMPORTANT]
> **GitLab Only** - This tool is designed exclusively for GitLab repositories using the GitLab API. It does not support GitHub, Bitbucket, or other Git platforms.

## ✨ Features

- 🦊 **GitLab API integration** - Direct integration with GitLab REST API
- 🎯 **Ticket search** - Automatically finds all associated commits
- 📋 **Modern interface** - Elegant TUI with adaptive colors
- 🔄 **Flexible sorting** - Chronological or grouped by ticket
- 💎 **Professional design** - Compatible with all terminals (light/dark)
- ⚡ **Performance** - Fast and lightweight (single binary)
- 🔒 **Secure** - Local configuration in `.env`
- 🌍 **Multi-platform** - Linux, macOS, Windows

## 📋 Prerequisites

Before using Cherry Cherry, you need:

1. **GitLab Account** - Access to a GitLab instance (gitlab.com or self-hosted)
2. **GitLab Personal Access Token** - With `read_api` and `read_repository` permissions
3. **Project Access** - Read access to the GitLab project you want to work with
4. **Go** (for building from source) - Version 1.19 or higher

## 🚀 Quick installation (3 seconds)

### Automatic installation (recommended)

```bash
git clone <repository>
cd cherry-picker-gui
./install.sh
```

The script will:
- ✅ Check dependencies (Go)
- ✅ Compile the application
- ✅ Install to `/usr/local/bin/cherry-cherry`
- ✅ Offer to create aliases (`cc`, `cherry`)
- ✅ Launch the configuration

**After installation, launch from anywhere:**

```bash
cherry           # Recommended alias (if configured)
cherry-cherry    # Full command
cc               # Alternative alias (if configured)
```

### Manual installation

```bash
# Method 1: With Makefile (recommended)
make install

# Method 2: Without global installation
make build
./bin/cherry-picker

# Method 3: Manual compilation
go build -o cherry-cherry .
./cherry-cherry
```

### Create aliases manually

Add to your `~/.bashrc` or `~/.zshrc`:

```bash
alias cherry='cherry-cherry'
alias cc='cherry-cherry'
```

Then reload:
```bash
source ~/.bashrc   # or ~/.zshrc
```

## Configuration

Create a `.env` file with your GitLab credentials:

```bash
cp .env.example .env
# Edit .env with your values
```

Required variables:

```bash
GITLAB_URL=https://gitlab.com
GITLAB_TOKEN=glpat-xxxxxxxxxxxx
PROJECT_ID=12345
```

The program automatically loads:
1. The `../.env` file (parent directory)
2. The `.env` file (local directory, takes priority)

### Get a GitLab token

1. GitLab → Settings → Access Tokens
2. Create a token with permissions:
   - `read_api`
   - `read_repository`
3. Copy the token to `.env`

## Usage

### Complete workflow

```bash
# 1. Launch the application
make run

# 2. Enter the ticket number
# Ex: 1234 or PROJ-1234

# 3. The app searches commits automatically

# 4. Select commits with ↑↓ and Space

# 5. Press Enter to cherry-pick

# 6. See results in real-time
```

### Keyboard shortcuts

#### Input screen
- `Enter` : Start search
- `Q` or `Ctrl+C` : Quit

#### Selection screen
- `↑/↓` or `K/J` : Navigate
- `Space` : Select/deselect
- `A` : Select/deselect all
- `Enter` : Start cherry-pick
- `Q` or `Ctrl+C` : Quit

#### Results screen
- `R` : New cherry-pick
- `Q` or `Ctrl+C` : Quit

## Advanced compilation

### Multi-platform compilation

```bash
# Compile for Linux, macOS, Windows
make build-all

# Binaries generated in bin/
# - cherry-picker-linux-amd64
# - cherry-picker-linux-arm64
# - cherry-picker-darwin-amd64 (macOS Intel)
# - cherry-picker-darwin-arm64 (macOS M1/M2)
# - cherry-picker-windows-amd64.exe
```

### Size optimization

```bash
# The Makefile already uses -ldflags="-s -w" to reduce size
# To go further with UPX:
upx --best --lzma bin/cherry-picker
```

### Manual compilation

```bash
# Install dependencies
go mod download
go mod tidy

# Simple compilation
go build -o cherry-picker .

# Optimized compilation
go build -o cherry-picker -ldflags="-s -w" .
```

## Project structure

```
cherry-picker-gui/
├── main.go           # Main source code
├── go.mod            # Go dependencies
├── Makefile          # Build commands
├── .env.example      # Configuration template
├── .gitignore        # Ignored files
└── README.md         # This documentation
```

## Go dependencies

- **github.com/charmbracelet/bubbletea** - Modern TUI framework
- **github.com/charmbracelet/lipgloss** - Styles and colors
- **github.com/charmbracelet/bubbles** - Reusable UI components
- **github.com/joho/godotenv** - Load .env files

## Comparison with bash script

| Aspect | Bash Script | Go TUI |
|--------|-------------|--------|
| Performance | Slow (curl, parsing) | Ultra fast |
| Interface | Command line | Modern interactive TUI |
| Selection | All or nothing | Individual selection |
| Real-time display | No | Yes |
| Navigation | No | Yes (↑↓) |
| Portability | Depends on curl, jq | Standalone binary |
| Experience | Basic | Smooth and pleasant |
| Size | ~6KB script | ~8-10MB binary (compressed ~3MB) |

## Makefile commands

```bash
make build      # Compile the application
make run        # Compile and launch
make install    # Global installation (sudo)
make deps       # Install dependencies
make clean      # Clean compiled files
make build-all  # Compile for all platforms
make help       # Show help
```

## Troubleshooting

### Go not installed

```bash
# Ubuntu/Debian
sudo apt install golang-go

# macOS
brew install go

# Arch Linux
sudo pacman -S go
```

### Error "GITLAB_TOKEN not defined"

Check:
- The `.env` file exists and contains the token
- The token is valid
- Token permissions include `read_api` and `read_repository`

### Compilation error

```bash
# Clean and reinstall dependencies
make clean
make deps
make build
```

### Conflict during cherry-pick

The application stops to let you resolve:

```bash
# See status
git status

# Resolve conflicts, then
git add .
git cherry-pick --continue

# Or abort
git cherry-pick --abort
```

## Development

### Launch in development mode

```bash
# With auto-reload (requires air)
go install github.com/cosmtrek/air@latest
air
```

### Tests

```bash
# Run tests (if added)
go test ./...

# With coverage
go test -cover ./...
```

### Contributing

1. Fork the project
2. Create a branch (`git checkout -b feature/new-feature`)
3. Commit your changes
4. Push to the branch
5. Open a Pull Request

## Technologies

- **Go** - Performant and concurrent language
- **Bubbletea** - Modern TUI framework (Elm architecture)
- **Lipgloss** - Elegant inline styles
- **Bubbles** - UI components (input, viewport, spinner)
- **GitLab API** - Fetch commits

## Resources

- [Bubbletea](https://github.com/charmbracelet/bubbletea) - TUI Framework
- [Lipgloss](https://github.com/charmbracelet/lipgloss) - Styles
- [GitLab API](https://docs.gitlab.com/ee/api/) - API Documentation

## License

Based on the original bash script `get_ticket_commits.sh`.

---

Made with ❤️ in Go + Bubbletea

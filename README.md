# Skills CLI

A powerful command-line tool for managing and applying development skills to your projects.

[![Go Version](https://img.shields.io/badge/Go-1.25.5-00ADD8?style=flat&logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

## 📚 What are Skills?

Skills are domain-specific knowledge bases that provide:

- **Best practices** for specific technologies (Go, Android, Python, etc.)
- **Configuration files** (.editorconfig, .golangci.yml, etc.)
- **Automation scripts** for common tasks
- **Documentation** and examples
- **Reference guides** for quick lookup

## ✨ Features

- 🚀 **Fetch skills** from [github.com/dyammarcano/skills](https://github.com/dyammarcano/skills)
- 📋 **List installed skills** with detailed metadata
- 📦 **Copy resources** (configs, scripts, docs) to your projects
- 🎨 **Multiple output formats** (text, markdown, JSON)
- 🔄 **Update skills** to latest versions
- 💾 **Local caching** for offline access

## 📦 Installation

### Download Pre-built Binary

Download the latest release for your platform:

```bash
# Linux
curl -L https://github.com/dyammarcano/skills-cli/releases/latest/download/skills-cli-linux -o skills-cli
chmod +x skills-cli
sudo mv skills-cli /usr/local/bin/

# macOS
curl -L https://github.com/dyammarcano/skills-cli/releases/latest/download/skills-cli-mac -o skills-cli
chmod +x skills-cli
sudo mv skills-cli /usr/local/bin/

# Windows (PowerShell)
Invoke-WebRequest -Uri "https://github.com/dyammarcano/skills-cli/releases/latest/download/skills-cli.exe" -OutFile "skills-cli.exe"
```

### Install with Go

```bash
go install github.com/dyammarcano/skills-cli@latest
```

### Build from Source

```bash
git clone https://github.com/dyammarcano/skills-cli.git
cd skills-cli/cli
go build -o skills-cli
```

## 🚀 Quick Start

### 1. List Available Skills

```bash
skills-cli fetch --list
```

**Output:**

```
Available Skills:

  - android-forensic
  - android-senior-dev
  - go-analyzer
  - go-expert
  - python-expert

Total: 5 skills
```

### 2. Fetch a Skill

```bash
skills-cli fetch go-analyzer
```

**Output:**

```
====================================
Remote Skill Installer
====================================
Repository: https://github.com/dyammarcano/skills
Branch: main
Skill: go-analyzer

ℹ Downloading files...

✓ Downloaded: SKILL.md
✓ Downloaded: examples.md
✓ Downloaded: reference.md
✓ Downloaded: .editorconfig
✓ Downloaded: .golangci.yml
✓ Downloaded: scripts/analyze.sh

====================================
✓ Skill installed: go-analyzer
Location: ~/.skills-cli/skills/go-analyzer
Files downloaded: 6
====================================
```

### 3. List Installed Skills

```bash
skills-cli list --metadata
```

### 4. Apply Skill to Project

```bash
# Copy configuration files to your Go project
skills-cli copy go-analyzer ~/my-go-project --configs

# Copy everything
skills-cli copy go-analyzer ~/my-go-project
```

## 📖 Commands

### `fetch` - Download Skills from GitHub

Fetch skills from the remote repository and install them locally.

```bash
skills-cli fetch [skill-name] [flags]
```

**Flags:**

- `-l, --list` - List available skills in remote repository
- `-d, --destination <dir>` - Custom installation directory
- `-u, --update` - Update existing skill
- `-f, --force` - Force overwrite without prompting
- `-b, --branch <name>` - Fetch from specific branch (default: main)

**Examples:**

```bash
# List remote skills
skills-cli fetch --list

# Fetch specific skill
skills-cli fetch go-analyzer

# Fetch to custom location
skills-cli fetch android-senior-dev --destination ./custom-skills

# Update existing skill
skills-cli fetch go-expert --update

# Force overwrite
skills-cli fetch python-expert --force

# Fetch from develop branch
skills-cli fetch go-analyzer --branch develop
```

### `list` - Inventory Installed Skills

Generate a comprehensive inventory of all installed skills and commands.

```bash
skills-cli list [flags]
```

**Flags:**

- `-f, --format <type>` - Output format: `text`, `markdown`, `json` (default: text)
- `-m, --metadata` - Show skill metadata (priority, triggers, project types)
- `-d, --details` - Show detailed info (file count, size)
- `--files` - Show complete file listing
- `-o, --output <file>` - Write to file instead of stdout

**Examples:**

```bash
# Basic listing
skills-cli list

# Show metadata
skills-cli list --metadata

# Detailed view
skills-cli list --metadata --details

# Generate markdown documentation
skills-cli list --format markdown --metadata --details -o SKILLS.md

# Generate JSON for automation
skills-cli list --format json --metadata -o skills.json

# Show all files
skills-cli list --files
```

**Sample Output:**

```
======================================
Skills & Commands Inventory
======================================
Repository: ~/.skills-cli/skills
Generated: 2025-12-27 01:30:45

Summary:
  Skills: 5
  Commands: 1

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
SKILLS
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

▸ go-analyzer
  Priority: high
  Project Types: go
  Auto Triggers: analyze, review, check, audit
  Structure:
    ✓ SKILL.md
    ✓ examples.md
    ✓ reference.md
  Configs:
    ✓ .editorconfig
    ✓ .golangci.yml
  Scripts: 1 file(s)
```

### `copy` - Copy Skill Resources

Copy configuration files, scripts, and documentation to your projects.

```bash
skills-cli copy [skill-name] [destination] [flags]
```

**Flags:**

- `--configs` - Copy only configuration files
- `--scripts` - Copy only scripts directory
- `--docs` - Copy only documentation files
- `--all` - Copy all resources (default)
- `-l, --list` - List available resources without copying
- `--dry-run` - Preview what would be copied
- `-f, --force` - Force overwrite without prompting

**Examples:**

```bash
# List available resources
skills-cli copy go-analyzer . --list

# Copy all resources
skills-cli copy go-analyzer /path/to/project

# Copy only configs
skills-cli copy go-analyzer . --configs

# Copy only scripts
skills-cli copy go-analyzer . --scripts

# Copy only documentation
skills-cli copy go-analyzer . --docs

# Preview changes (dry run)
skills-cli copy android-senior-dev ~/project --dry-run

# Force overwrite
skills-cli copy go-expert ~/project --force
```

**Sample Output:**

```
======================================
Skill Resource Copy Tool
======================================
Skill: go-analyzer
Destination: /home/user/my-project

Available Resources:

Configuration Files:
  - .editorconfig
  - .golangci.yml

Scripts:
  - scripts/analyze.sh

======================================
Copying Resources
======================================

✓ Copied: .editorconfig
✓ Copied: .golangci.yml
✓ Copied: scripts/ directory (1 files)

======================================
Copy complete: 3 item(s)
======================================
```

## ⚙️ Configuration

### Global Flags

Available for all commands:

```bash
--skills-dir <path>      # Custom skills directory (default: ~/.skills-cli/skills)
--commands-dir <path>    # Custom commands directory (default: ~/.skills-cli/commands)
```

**Example:**

```bash
skills-cli list --skills-dir ./my-custom-skills --metadata
```

### Environment Variables

You can set default directories via environment variables:

```bash
export SKILLS_CLI_DIR="$HOME/.my-skills"
export SKILLS_CLI_COMMANDS="$HOME/.my-commands"
```

### Default Directories

- **Skills**: `~/.skills-cli/skills/`
- **Commands**: `~/.skills-cli/commands/`

## 🎯 Use Cases

### 1. Set Up Go Project Standards

```bash
# Fetch Go analyzer skill
skills-cli fetch go-analyzer

# Copy configs to your project
cd ~/my-go-project
skills-cli copy go-analyzer . --configs

# Result:
# ✓ .editorconfig
# ✓ .golangci.yml
```

### 2. Analyze Go Code Quality

```bash
# Fetch skill with analysis scripts
skills-cli fetch go-analyzer

# Copy scripts to your project
skills-cli copy go-analyzer ~/my-project --scripts

# Run analysis
cd ~/my-project
./scripts/analyze.sh
```

### 3. Generate Documentation

```bash
# List all skills in markdown format
skills-cli list --format markdown --metadata --details -o SKILLS.md

# Result: SKILLS.md with complete inventory
```

### 4. Team Onboarding

```bash
# Create setup script for new team members
cat > setup.sh << 'EOF'
#!/bin/bash
skills-cli fetch go-analyzer
skills-cli fetch go-expert
skills-cli list --metadata
EOF

chmod +x setup.sh
```

### 5. CI/CD Integration

```bash
# In your CI pipeline
skills-cli fetch go-analyzer --force
skills-cli copy go-analyzer . --configs --force
golangci-lint run ./...
```

## 📁 Available Skills

Current skills in the repository:

| Skill                  | Description                          | Project Type | Priority |
|------------------------|--------------------------------------|--------------|----------|
| **go-analyzer**        | Go code quality analysis and linting | Go           | High     |
| **go-expert**          | Go development best practices        | Go           | Medium   |
| **android-forensic**   | APK analysis and reverse engineering | Android      | High     |
| **android-senior-dev** | Production Android development       | Android      | Medium   |
| **python-expert**      | Python development guidance          | Python       | Medium   |

## 🛠️ Development

### Building

```bash
cd cli
go build -o skills-cli
```

### Testing

```bash
go test ./...
```

### Cross-Platform Builds

```bash
# Linux
GOOS=linux GOARCH=amd64 go build -o skills-cli-linux

# macOS
GOOS=darwin GOARCH=amd64 go build -o skills-cli-mac

# Windows
GOOS=windows GOARCH=amd64 go build -o skills-cli.exe
```

### Project Structure

```
cli/
├── cmd/              # Cobra commands
│   ├── root.go      # Root command
│   ├── fetch.go     # Fetch command
│   ├── list.go      # List command
│   └── copy.go      # Copy command
├── pkg/
│   └── skills/      # Core logic
│       ├── models.go   # Data structures
│       ├── fetch.go    # GitHub integration
│       ├── list.go     # Inventory generation
│       └── copy.go     # File operations
├── main.go          # Entry point
└── go.mod           # Dependencies
```

## 🤝 Contributing

Contributions are welcome! Please:

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

### Adding New Skills

To add a new skill to the repository:

```bash
cd skills
./scripts/new-skill.sh my-new-skill programming
```

See [CONTRIBUTING.md](../CONTRIBUTING.md) for detailed guidelines.

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🔗 Links

- **Repository**: [github.com/dyammarcano/skills-cli](https://github.com/dyammarcano/skills-cli)
- **Skills Repository**: [github.com/dyammarcano/skills](https://github.com/dyammarcano/skills)
- **Issues**: [github.com/dyammarcano/skills-cli/issues](https://github.com/dyammarcano/skills-cli/issues)
- **Releases**: [github.com/dyammarcano/skills-cli/releases](https://github.com/dyammarcano/skills-cli/releases)

## 🙏 Acknowledgments

Built with:

- [Cobra](https://github.com/spf13/cobra) - CLI framework
- [go-yaml](https://github.com/go-yaml/yaml) - YAML parsing

## 📧 Support

For questions and support:

- Open an [issue](https://github.com/dyammarcano/skills-cli/issues)
- Check the [documentation](https://github.com/dyammarcano/skills)

---

Made with ❤️ by the Skills CLI team

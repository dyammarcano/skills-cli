package cmd

import (
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var (
	// Global flags
	skillsDir   string
	commandsDir string
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "skills-cli",
	Short: "Skills CLI - Manage and apply development skills",
	Long: `Skills CLI - A tool to fetch, list, and copy development skills.

Skills are domain-specific knowledge bases that extend your development
capabilities. This CLI helps you:

  • Fetch skills from github.com/dyammarcano/skills
  • List installed skills with detailed metadata
  • Copy skill resources (configs, scripts, docs) to your projects

Repository: https://github.com/dyammarcano/skills

Examples:
  # Fetch a skill from GitHub
  skills-cli fetch go-analyzer

  # List all installed skills
  skills-cli list --metadata

  # Copy skill configs to your project
  skills-cli copy go-analyzer /path/to/project --configs`,
	Version: "1.0.0",
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	// Set default directories
	homeDir, _ := os.UserHomeDir()
	defaultSkillsDir := filepath.Join(homeDir, ".skills-cli", "skills")
	defaultCommandsDir := filepath.Join(homeDir, ".skills-cli", "commands")

	// Global persistent flags (available to all commands)
	rootCmd.PersistentFlags().StringVar(&skillsDir, "skills-dir", defaultSkillsDir, "Directory containing skills")
	rootCmd.PersistentFlags().StringVar(&commandsDir, "commands-dir", defaultCommandsDir, "Directory containing commands")
}

package cmd

import (
	"fmt"
	"path/filepath"

	"github.com/dyammarcano/skills-cli/pkg/skills"
	"github.com/spf13/cobra"
)

var (
	copyDest     string
	copyConfigs  bool
	copyScripts  bool
	copyDocs     bool
	copyAll      bool
	copyListOnly bool
	copyDryRun   bool
	copyForce    bool
)

var copyCmd = &cobra.Command{
	Use:   "copy [skill-name] [destination]",
	Short: "Copy skill resources to a directory",
	Long: `Copy configuration files, scripts, and documentation from a skill to a target directory.

This command allows you to selectively copy resources from installed skills
to your projects. You can copy all resources or choose specific types.

Examples:
  # List available resources
  skills-cli copy go-analyzer . --list

  # Copy all resources to current directory
  skills-cli copy go-analyzer .

  # Copy to specific directory
  skills-cli copy go-analyzer /path/to/project

  # Copy only configuration files
  skills-cli copy go-analyzer . --configs

  # Copy only scripts
  skills-cli copy go-analyzer . --scripts

  # Copy only documentation
  skills-cli copy go-analyzer . --docs

  # Dry run to preview changes
  skills-cli copy android-senior-dev ~/project --dry-run

  # Force overwrite without prompting
  skills-cli copy go-expert ~/project --force`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Validate arguments
		if len(args) < 1 {
			return fmt.Errorf("skill name is required")
		}

		skillName := args[0]

		// Get destination
		if len(args) >= 2 {
			copyDest = args[1]
		} else if copyDest == "" {
			copyDest = "."
		}

		// Convert to an absolute path
		absDestination, err := filepath.Abs(copyDest)
		if err != nil {
			return fmt.Errorf("invalid destination path: %w", err)
		}

		// If specific options set, disable copyAll
		if copyConfigs || copyScripts || copyDocs {
			copyAll = false
		} else {
			copyAll = true
		}

		opts := skills.CopyOptions{
			SkillName:   skillName,
			SkillsDir:   skillsDir,
			Destination: absDestination,
			CopyConfigs: copyConfigs,
			CopyScripts: copyScripts,
			CopyDocs:    copyDocs,
			CopyAll:     copyAll,
			ListOnly:    copyListOnly,
			DryRun:      copyDryRun,
			Force:       copyForce,
		}

		return skills.CopySkill(opts)
	},
}

func init() {
	rootCmd.AddCommand(copyCmd)

	copyCmd.Flags().StringVarP(&copyDest, "destination", "d", "", "Destination directory (can also be 2nd argument)")
	copyCmd.Flags().BoolVar(&copyConfigs, "configs", false, "Copy only configuration files (.editorconfig, .golangci.yml, etc.)")
	copyCmd.Flags().BoolVar(&copyScripts, "scripts", false, "Copy only scripts directory")
	copyCmd.Flags().BoolVar(&copyDocs, "docs", false, "Copy only documentation (examples.md, reference.md)")
	copyCmd.Flags().BoolVar(&copyAll, "all", false, "Copy all resources (default if no specific flags set)")
	copyCmd.Flags().BoolVarP(&copyListOnly, "list", "l", false, "List available resources without copying")
	copyCmd.Flags().BoolVar(&copyDryRun, "dry-run", false, "Show what would be copied without actually copying")
	copyCmd.Flags().BoolVarP(&copyForce, "force", "f", false, "Force overwrite without prompting")
}

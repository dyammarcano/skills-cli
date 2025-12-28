package cmd

import (
	"github.com/dyammarcano/skills-cli/pkg/skills"
	"github.com/spf13/cobra"
)

var (
	listFormat       string
	listShowDetails  bool
	listShowMetadata bool
	listShowFiles    bool
	listOutputFile   string
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List installed skills and commands",
	Long: `Generate an inventory of all installed skills and commands.

The list command scans your local skills directory and generates
a comprehensive inventory with various output formats.

Examples:
  # Basic listing
  skills-cli list

  # Show detailed information with metadata
  skills-cli list --details --metadata

  # Generate markdown documentation
  skills-cli list --format markdown --metadata --details --output SKILLS.md

  # Generate JSON catalog for automation
  skills-cli list --format json --metadata --output skills.json

  # Show all files in each skill
  skills-cli list --files`,
	RunE: func(cmd *cobra.Command, args []string) error {
		opts := skills.ListOptions{
			SkillsDir:    skillsDir,
			CommandsDir:  commandsDir,
			Format:       listFormat,
			ShowDetails:  listShowDetails,
			ShowMetadata: listShowMetadata,
			ShowFiles:    listShowFiles,
			OutputFile:   listOutputFile,
		}

		return skills.ListSkills(opts)
	},
}

func init() {
	rootCmd.AddCommand(listCmd)

	listCmd.Flags().StringVarP(&listFormat, "format", "f", "text", "Output format: text, markdown, json")
	listCmd.Flags().BoolVarP(&listShowDetails, "details", "d", false, "Show detailed information (file count, size)")
	listCmd.Flags().BoolVarP(&listShowMetadata, "metadata", "m", false, "Show skill metadata (priority, triggers, etc.)")
	listCmd.Flags().BoolVar(&listShowFiles, "files", false, "Show complete file listing for each skill")
	listCmd.Flags().StringVarP(&listOutputFile, "output", "o", "", "Write output to file instead of stdout")
}

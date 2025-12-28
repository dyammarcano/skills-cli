package cmd

import (
	"fmt"

	"github.com/dyammarcano/skills-cli/pkg/skills"
	"github.com/spf13/cobra"
)

var (
	fetchDest     string
	fetchForce    bool
	fetchUpdate   bool
	fetchBranch   string
	fetchListOnly bool
)

var fetchCmd = &cobra.Command{
	Use:   "fetch [skill-name]",
	Short: "Fetch a skill from the remote GitHub repository",
	Long: `Download and install a skill from the remote GitHub repository.

The fetch command downloads skills from github.com/dyammarcano/skills
and installs them locally for use with your projects.

Examples:
  # List available skills
  skills-cli fetch --list

  # Fetch a specific skill
  skills-cli fetch go-analyzer

  # Fetch to custom location
  skills-cli fetch android-senior-dev --destination /path/to/custom

  # Update existing skill
  skills-cli fetch go-expert --update

  # Force overwrite
  skills-cli fetch python-expert --force`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// List remote skills
		if fetchListOnly {
			return skills.ListRemoteSkills()
		}

		// Validate arguments
		if len(args) < 1 {
			return fmt.Errorf("skill name is required\n\nUse 'skills-cli fetch --list' to see available skills")
		}

		skillName := args[0]

		// Use default destination if not specified
		if fetchDest == "" {
			fetchDest = skillsDir
		}

		opts := skills.FetchOptions{
			SkillName:   skillName,
			Destination: fetchDest,
			Force:       fetchForce,
			Update:      fetchUpdate,
			Branch:      fetchBranch,
		}

		return skills.FetchSkill(opts)
	},
}

func init() {
	rootCmd.AddCommand(fetchCmd)

	fetchCmd.Flags().StringVarP(&fetchDest, "destination", "d", "", "Destination directory (default: skills-dir)")
	fetchCmd.Flags().BoolVarP(&fetchForce, "force", "f", false, "Force overwrite without prompting")
	fetchCmd.Flags().BoolVarP(&fetchUpdate, "update", "u", false, "Update existing skill")
	fetchCmd.Flags().StringVarP(&fetchBranch, "branch", "b", "main", "Branch to fetch from")
	fetchCmd.Flags().BoolVarP(&fetchListOnly, "list", "l", false, "List available skills in remote repository")
}

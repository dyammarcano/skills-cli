package skills

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ListOptions contains options for listing skills
type ListOptions struct {
	SkillsDir    string
	CommandsDir  string
	Format       string // text, markdown, json
	ShowDetails  bool
	ShowMetadata bool
	ShowFiles    bool
	OutputFile   string
}

// ListSkills generates an inventory of all skills and commands
func ListSkills(opts ListOptions) error {
	// Build inventory
	inventory, err := buildInventory(opts)
	if err != nil {
		return fmt.Errorf("failed to build inventory: %w", err)
	}

	// Generate output based on format
	var output string
	switch opts.Format {
	case "json":
		output, err = generateJSONOutput(inventory)
	case "markdown":
		output = generateMarkdownOutput(inventory, opts)
	default: // text
		output = generateTextOutput(inventory, opts)
	}

	if err != nil {
		return fmt.Errorf("failed to generate output: %w", err)
	}

	// Write to file or stdout
	if opts.OutputFile != "" {
		if err := os.WriteFile(opts.OutputFile, []byte(output), 0644); err != nil {
			return fmt.Errorf("failed to write output file: %w", err)
		}
		fmt.Printf("Inventory written to: %s\n", opts.OutputFile)
	} else {
		fmt.Print(output)
	}

	return nil
}

func buildInventory(opts ListOptions) (*Inventory, error) {
	inventory := &Inventory{
		Repository: opts.SkillsDir,
		Generated:  time.Now().Format(time.RFC3339),
		Skills:     []SkillInfo{},
		Commands:   []Command{},
	}

	// Scan skills directory
	if dirExists(opts.SkillsDir) {
		entries, err := os.ReadDir(opts.SkillsDir)
		if err != nil {
			return nil, fmt.Errorf("failed to read skills directory: %w", err)
		}

		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}

			skillPath := filepath.Join(opts.SkillsDir, entry.Name())

			// Parse skill metadata
			skill, err := ParseSkillFrontmatter(skillPath)
			if err != nil {
				// Skip if no valid SKILL.md
				continue
			}

			// Get skill structure
			structure, err := GetSkillStructure(skillPath)
			if err != nil {
				continue
			}

			skillInfo := SkillInfo{
				Skill:     skill,
				Structure: structure,
			}

			// Get additional details if requested
			if opts.ShowDetails {
				fileCount, _ := CountFiles(skillPath)
				skillInfo.FileCount = fileCount

				size, _ := GetDirSize(skillPath)
				skillInfo.Size = FormatBytes(size)
			}

			inventory.Skills = append(inventory.Skills, skillInfo)
		}
	}

	// Scan commands directory
	if dirExists(opts.CommandsDir) {
		entries, err := os.ReadDir(opts.CommandsDir)
		if err == nil {
			for _, entry := range entries {
				if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
					continue
				}

				cmdPath := filepath.Join(opts.CommandsDir, entry.Name())
				cmdName := strings.TrimSuffix(entry.Name(), ".md")

				cmd := Command{
					Name: cmdName,
					File: cmdPath,
				}

				// Get details if requested
				if opts.ShowDetails {
					info, err := entry.Info()
					if err == nil {
						cmd.Size = info.Size()
					}

					// Read first line as description
					data, err := os.ReadFile(cmdPath)
					if err == nil {
						lines := strings.Split(string(data), "\n")
						if len(lines) > 0 {
							cmd.Description = strings.TrimPrefix(strings.TrimSpace(lines[0]), "# ")
						}
						cmd.Lines = len(lines)
					}
				}

				inventory.Commands = append(inventory.Commands, cmd)
			}
		}
	}

	// Update summary
	inventory.Summary.SkillCount = len(inventory.Skills)
	inventory.Summary.CommandCount = len(inventory.Commands)

	return inventory, nil
}

func generateTextOutput(inventory *Inventory, opts ListOptions) string {
	var sb strings.Builder

	sb.WriteString("======================================\n")
	sb.WriteString("Skills & Commands Inventory\n")
	sb.WriteString("======================================\n")
	sb.WriteString(fmt.Sprintf("Repository: %s\n", inventory.Repository))
	sb.WriteString(fmt.Sprintf("Generated: %s\n\n", time.Now().Format("2006-01-02 15:04:05")))

	sb.WriteString("Summary:\n")
	sb.WriteString(fmt.Sprintf("  Skills: %d\n", inventory.Summary.SkillCount))
	sb.WriteString(fmt.Sprintf("  Commands: %d\n\n", inventory.Summary.CommandCount))

	sb.WriteString("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
	sb.WriteString("SKILLS\n")
	sb.WriteString("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n\n")

	for _, skillInfo := range inventory.Skills {
		sb.WriteString(fmt.Sprintf("▸ %s\n", skillInfo.Skill.Name))

		if opts.ShowMetadata {
			if skillInfo.Skill.Description != "" {
				sb.WriteString(fmt.Sprintf("  Description: %s\n", skillInfo.Skill.Description))
			}
			if skillInfo.Skill.Priority != "" {
				sb.WriteString(fmt.Sprintf("  Priority: %s\n", skillInfo.Skill.Priority))
			}
			if len(skillInfo.Skill.ProjectTypes) > 0 {
				sb.WriteString(fmt.Sprintf("  Project Types: %s\n", strings.Join(skillInfo.Skill.ProjectTypes, ", ")))
			}
			if len(skillInfo.Skill.AutoTriggers) > 0 {
				sb.WriteString(fmt.Sprintf("  Auto Triggers: %s\n", strings.Join(skillInfo.Skill.AutoTriggers, ", ")))
			}
		}

		if opts.ShowDetails {
			sb.WriteString(fmt.Sprintf("  Files: %d\n", skillInfo.FileCount))
			sb.WriteString(fmt.Sprintf("  Size: %s\n", skillInfo.Size))
		}

		sb.WriteString("  Structure:\n")
		if skillInfo.Structure.HasSkillMD {
			sb.WriteString("    ✓ SKILL.md\n")
		}
		if skillInfo.Structure.HasExamplesMD {
			sb.WriteString("    ✓ examples.md\n")
		}
		if skillInfo.Structure.HasReferenceMD {
			sb.WriteString("    ✓ reference.md\n")
		}
		if skillInfo.Structure.HasReadmeMD {
			sb.WriteString("    ✓ README.md\n")
		}

		if len(skillInfo.Structure.ConfigFiles) > 0 {
			sb.WriteString("  Configs:\n")
			for _, cf := range skillInfo.Structure.ConfigFiles {
				sb.WriteString(fmt.Sprintf("    ✓ %s\n", cf))
			}
		}

		if skillInfo.Structure.HasScripts {
			sb.WriteString(fmt.Sprintf("  Scripts: %d file(s)\n", len(skillInfo.Structure.ScriptFiles)))
			if opts.ShowFiles {
				for _, sf := range skillInfo.Structure.ScriptFiles {
					sb.WriteString(fmt.Sprintf("    ✓ %s\n", sf))
				}
			}
		}

		sb.WriteString("\n")
	}

	if len(inventory.Commands) > 0 {
		sb.WriteString("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
		sb.WriteString("COMMANDS\n")
		sb.WriteString("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n\n")

		for _, cmd := range inventory.Commands {
			sb.WriteString(fmt.Sprintf("▸ /%s\n", cmd.Name))

			if opts.ShowDetails {
				sb.WriteString(fmt.Sprintf("  File: %s\n", cmd.File))
				sb.WriteString(fmt.Sprintf("  Size: %s\n", FormatBytes(cmd.Size)))
				sb.WriteString(fmt.Sprintf("  Lines: %d\n", cmd.Lines))
				if cmd.Description != "" {
					sb.WriteString(fmt.Sprintf("  Description: %s\n", cmd.Description))
				}
			}

			sb.WriteString("\n")
		}
	}

	return sb.String()
}

func generateMarkdownOutput(inventory *Inventory, opts ListOptions) string {
	var sb strings.Builder

	sb.WriteString("# Skills & Commands Inventory\n\n")
	sb.WriteString(fmt.Sprintf("**Repository:** %s\n\n", inventory.Repository))
	sb.WriteString(fmt.Sprintf("**Generated:** %s\n\n", time.Now().Format("2006-01-02 15:04:05")))

	sb.WriteString("## Summary\n\n")
	sb.WriteString(fmt.Sprintf("- **Skills:** %d\n", inventory.Summary.SkillCount))
	sb.WriteString(fmt.Sprintf("- **Commands:** %d\n\n", inventory.Summary.CommandCount))

	sb.WriteString("## Skills\n\n")

	for _, skillInfo := range inventory.Skills {
		sb.WriteString(fmt.Sprintf("### %s\n\n", skillInfo.Skill.Name))

		if opts.ShowMetadata {
			sb.WriteString("**Metadata:**\n\n")
			if skillInfo.Skill.Description != "" {
				sb.WriteString(fmt.Sprintf("- **Description:** %s\n", skillInfo.Skill.Description))
			}
			if skillInfo.Skill.Priority != "" {
				sb.WriteString(fmt.Sprintf("- **Priority:** %s\n", skillInfo.Skill.Priority))
			}
			if len(skillInfo.Skill.ProjectTypes) > 0 {
				sb.WriteString(fmt.Sprintf("- **Project Types:** %s\n", strings.Join(skillInfo.Skill.ProjectTypes, ", ")))
			}
			if len(skillInfo.Skill.AutoTriggers) > 0 {
				sb.WriteString(fmt.Sprintf("- **Auto Triggers:** %s\n", strings.Join(skillInfo.Skill.AutoTriggers, ", ")))
			}
			sb.WriteString("\n")
		}

		if opts.ShowDetails {
			sb.WriteString("**Details:**\n\n")
			sb.WriteString(fmt.Sprintf("- **Files:** %d\n", skillInfo.FileCount))
			sb.WriteString(fmt.Sprintf("- **Size:** %s\n\n", skillInfo.Size))
		}

		sb.WriteString("**Structure:**\n\n")
		if skillInfo.Structure.HasSkillMD {
			sb.WriteString("- ✅ SKILL.md\n")
		}
		if skillInfo.Structure.HasExamplesMD {
			sb.WriteString("- ✅ examples.md\n")
		}
		if skillInfo.Structure.HasReferenceMD {
			sb.WriteString("- ✅ reference.md\n")
		}
		if skillInfo.Structure.HasReadmeMD {
			sb.WriteString("- ✅ README.md\n")
		}

		if len(skillInfo.Structure.ConfigFiles) > 0 {
			sb.WriteString("\n**Configuration Files:**\n\n")
			for _, cf := range skillInfo.Structure.ConfigFiles {
				sb.WriteString(fmt.Sprintf("- ✅ `%s`\n", cf))
			}
		}

		if skillInfo.Structure.HasScripts {
			sb.WriteString(fmt.Sprintf("\n**Scripts:** %d file(s)\n\n", len(skillInfo.Structure.ScriptFiles)))
			if opts.ShowFiles {
				for _, sf := range skillInfo.Structure.ScriptFiles {
					sb.WriteString(fmt.Sprintf("- `%s`\n", sf))
				}
			}
		}

		sb.WriteString("\n")
	}

	if len(inventory.Commands) > 0 {
		sb.WriteString("## Commands\n\n")

		for _, cmd := range inventory.Commands {
			sb.WriteString(fmt.Sprintf("### /%s\n\n", cmd.Name))

			if opts.ShowDetails {
				sb.WriteString(fmt.Sprintf("- **File:** `%s`\n", cmd.File))
				sb.WriteString(fmt.Sprintf("- **Size:** %s\n", FormatBytes(cmd.Size)))
				sb.WriteString(fmt.Sprintf("- **Lines:** %d\n", cmd.Lines))
				if cmd.Description != "" {
					sb.WriteString(fmt.Sprintf("- **Description:** %s\n", cmd.Description))
				}
			}

			sb.WriteString("\n")
		}
	}

	return sb.String()
}

func generateJSONOutput(inventory *Inventory) (string, error) {
	data, err := json.MarshalIndent(inventory, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}

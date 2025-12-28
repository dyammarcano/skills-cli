package skills

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Skill represents a skill with its metadata
type Skill struct {
	Name         string   `yaml:"name" json:"name"`
	Description  string   `yaml:"description" json:"description"`
	ProjectTypes []string `yaml:"project_types" json:"project_types"`
	Activation   []string `yaml:"activation" json:"activation"`
	Priority     string   `yaml:"priority" json:"priority"`
	AutoTriggers []string `yaml:"auto_triggers" json:"auto_triggers"`
	Path         string   `yaml:"-" json:"path"`
}

// SkillStructure represents files in a skill directory
type SkillStructure struct {
	HasSkillMD     bool     `json:"has_skill_md"`
	HasExamplesMD  bool     `json:"has_examples_md"`
	HasReferenceMD bool     `json:"has_reference_md"`
	HasReadmeMD    bool     `json:"has_readme_md"`
	HasScripts     bool     `json:"has_scripts"`
	ConfigFiles    []string `json:"config_files"`
	ScriptFiles    []string `json:"script_files"`
}

// SkillInfo combines skill metadata and structure
type SkillInfo struct {
	Skill     *Skill          `json:"skill"`
	Structure *SkillStructure `json:"structure"`
	FileCount int             `json:"file_count"`
	Size      string          `json:"size"`
}

// Command represents a slash command
type Command struct {
	Name        string `json:"name"`
	File        string `json:"file"`
	Description string `json:"description"`
	Lines       int    `json:"lines,omitempty"`
	Size        int64  `json:"size,omitempty"`
}

// Inventory represents the complete skills inventory
type Inventory struct {
	Repository string      `json:"repository"`
	Generated  string      `json:"generated"`
	Summary    Summary     `json:"summary"`
	Skills     []SkillInfo `json:"skills"`
	Commands   []Command   `json:"commands"`
}

// Summary contains inventory statistics
type Summary struct {
	SkillCount   int `json:"skill_count"`
	CommandCount int `json:"command_count"`
}

// ParseSkillFrontmatter extracts frontmatter from SKILL.md
func ParseSkillFrontmatter(skillPath string) (*Skill, error) {
	skillFile := filepath.Join(skillPath, "SKILL.md")

	data, err := os.ReadFile(skillFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read SKILL.md: %w", err)
	}

	// Extract frontmatter between --- markers
	content := string(data)
	lines := strings.Split(content, "\n")

	var frontmatterLines []string
	inFrontmatter := false
	frontmatterCount := 0

	for _, line := range lines {
		if strings.TrimSpace(line) == "---" {
			frontmatterCount++
			if frontmatterCount == 1 {
				inFrontmatter = true
				continue
			} else if frontmatterCount == 2 {
				break
			}
		}

		if inFrontmatter {
			frontmatterLines = append(frontmatterLines, line)
		}
	}

	if len(frontmatterLines) == 0 {
		return nil, fmt.Errorf("no frontmatter found in SKILL.md")
	}

	// Parse YAML frontmatter
	var skill Skill
	frontmatterYAML := strings.Join(frontmatterLines, "\n")

	if err := yaml.Unmarshal([]byte(frontmatterYAML), &skill); err != nil {
		return nil, fmt.Errorf("failed to parse frontmatter: %w", err)
	}

	skill.Path = skillPath
	return &skill, nil
}

// GetSkillStructure analyzes the skill directory structure
func GetSkillStructure(skillPath string) (*SkillStructure, error) {
	structure := &SkillStructure{
		ConfigFiles: []string{},
		ScriptFiles: []string{},
	}

	// Check for main files
	structure.HasSkillMD = fileExists(filepath.Join(skillPath, "SKILL.md"))
	structure.HasExamplesMD = fileExists(filepath.Join(skillPath, "examples.md"))
	structure.HasReferenceMD = fileExists(filepath.Join(skillPath, "reference.md"))
	structure.HasReadmeMD = fileExists(filepath.Join(skillPath, "README.md"))

	// Check for config files
	configFiles := []string{".editorconfig", ".golangci.yml", ".golangci.yaml", "golangci.yml"}
	for _, cf := range configFiles {
		cfPath := filepath.Join(skillPath, cf)
		if fileExists(cfPath) {
			structure.ConfigFiles = append(structure.ConfigFiles, cf)
		}
	}

	// Check for scripts directory
	scriptsDir := filepath.Join(skillPath, "scripts")
	if dirExists(scriptsDir) {
		structure.HasScripts = true

		entries, err := os.ReadDir(scriptsDir)
		if err == nil {
			for _, entry := range entries {
				if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sh") {
					structure.ScriptFiles = append(structure.ScriptFiles, entry.Name())
				}
			}
		}
	}

	return structure, nil
}

// Helper functions
func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// CountFiles recursively counts files in a directory
func CountFiles(dir string) (int, error) {
	count := 0

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			count++
		}
		return nil
	})

	return count, err
}

// GetDirSize calculates directory size
func GetDirSize(dir string) (int64, error) {
	var size int64

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			size += info.Size()
		}
		return nil
	})

	return size, err
}

// FormatBytes converts bytes to human-readable format
func FormatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

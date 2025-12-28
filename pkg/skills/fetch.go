package skills

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const (
	// GitHub repository configuration
	RemoteRepo    = "https://github.com/dyammarcano/skills"
	RemoteRaw     = "https://raw.githubusercontent.com/dyammarcano/skills/main"
	RemoteAPI     = "https://api.github.com/repos/dyammarcano/skills"
	DefaultBranch = "main"
)

// GitHubContent represents GitHub API response for directory contents
type GitHubContent struct {
	Name        string `json:"name"`
	Path        string `json:"path"`
	Type        string `json:"type"`
	DownloadURL string `json:"download_url"`
}

// FetchOptions contains options for fetching skills
type FetchOptions struct {
	SkillName   string
	Destination string
	Force       bool
	Update      bool
	Branch      string
}

// FetchSkill downloads a skill from the remote repository
func FetchSkill(opts FetchOptions) error {
	if opts.Branch == "" {
		opts.Branch = DefaultBranch
	}

	rawBaseURL := fmt.Sprintf("https://raw.githubusercontent.com/dyammarcano/skills/%s", opts.Branch)
	apiBaseURL := fmt.Sprintf("%s/contents/skills/%s", RemoteAPI, opts.SkillName)

	fmt.Printf("====================================\n")
	fmt.Printf("Remote Skill Installer\n")
	fmt.Printf("====================================\n")
	fmt.Printf("Repository: %s\n", RemoteRepo)
	fmt.Printf("Branch: %s\n", opts.Branch)
	fmt.Printf("Skill: %s\n", opts.SkillName)
	fmt.Printf("Destination: %s\n\n", opts.Destination)

	// Check if skill exists remotely
	fmt.Printf("ℹ Fetching skill structure for: %s\n", opts.SkillName)

	contents, err := getGitHubDirectoryContents(apiBaseURL)
	if err != nil {
		return fmt.Errorf("skill '%s' not found in remote repository: %w", opts.SkillName, err)
	}

	skillDir := filepath.Join(opts.Destination, opts.SkillName)

	// Check if skill already exists locally
	if dirExists(skillDir) && !opts.Force {
		fmt.Printf("⚠ Skill '%s' already exists at: %s\n", opts.SkillName, skillDir)
		if !promptYesNo("Overwrite?") {
			fmt.Println("ℹ Aborted")
			return nil
		}
	}

	// Create skill directory
	if err := os.MkdirAll(skillDir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	fmt.Printf("ℹ Downloading files...\n\n")

	downloaded := 0
	failed := 0

	// Download files
	for _, content := range contents {
		if content.Type == "file" {
			remotePath := fmt.Sprintf("skills/%s/%s", opts.SkillName, content.Name)
			localPath := filepath.Join(skillDir, content.Name)

			if err := downloadFile(rawBaseURL, remotePath, localPath); err != nil {
				fmt.Printf("⚠ Failed to download: %s\n", content.Name)
				failed++
			} else {
				fmt.Printf("✓ Downloaded: %s\n", content.Name)
				downloaded++
			}
		} else if content.Type == "dir" && content.Name == "scripts" {
			// Download scripts directory
			scriptsAPI := fmt.Sprintf("%s/scripts", apiBaseURL)
			scriptsDir := filepath.Join(skillDir, "scripts")

			if err := os.MkdirAll(scriptsDir, 0755); err != nil {
				fmt.Printf("⚠ Failed to create scripts directory\n")
				continue
			}

			scriptContents, err := getGitHubDirectoryContents(scriptsAPI)
			if err != nil {
				fmt.Printf("⚠ Failed to fetch scripts directory\n")
				continue
			}

			fmt.Printf("ℹ Downloading scripts...\n")

			for _, script := range scriptContents {
				if script.Type == "file" {
					remotePath := fmt.Sprintf("skills/%s/scripts/%s", opts.SkillName, script.Name)
					localPath := filepath.Join(scriptsDir, script.Name)

					if err := downloadFile(rawBaseURL, remotePath, localPath); err != nil {
						fmt.Printf("⚠ Failed to download: scripts/%s\n", script.Name)
						failed++
					} else {
						fmt.Printf("✓ Downloaded: scripts/%s\n", script.Name)

						// Make shell scripts executable
						if strings.HasSuffix(script.Name, ".sh") {
							os.Chmod(localPath, 0755)
						}

						downloaded++
					}
				}
			}
		}
	}

	fmt.Printf("\n====================================\n")
	fmt.Printf("✓ Skill installed: %s\n", opts.SkillName)
	fmt.Printf("Location: %s\n", skillDir)
	fmt.Printf("Files downloaded: %d\n", downloaded)
	if failed > 0 {
		fmt.Printf("⚠ Files failed: %d\n", failed)
	}
	fmt.Printf("====================================\n")

	return nil
}

// ListRemoteSkills fetches and displays available skills from GitHub
func ListRemoteSkills() error {
	fmt.Printf("ℹ Fetching skill list from %s...\n\n", RemoteRepo)

	apiURL := fmt.Sprintf("%s/contents/skills", RemoteAPI)

	contents, err := getGitHubDirectoryContents(apiURL)
	if err != nil {
		return fmt.Errorf("failed to fetch skills list: %w", err)
	}

	fmt.Println("Available Skills:")
	fmt.Println()

	skillCount := 0
	for _, content := range contents {
		if content.Type == "dir" {
			fmt.Printf("  - %s\n", content.Name)
			skillCount++
		}
	}

	fmt.Printf("\nTotal: %d skills\n", skillCount)
	return nil
}

// Helper functions

func getGitHubDirectoryContents(apiURL string) ([]GitHubContent, error) {
	resp, err := http.Get(apiURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("not found")
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API returned status: %d", resp.StatusCode)
	}

	var contents []GitHubContent
	if err := json.NewDecoder(resp.Body).Decode(&contents); err != nil {
		return nil, err
	}

	return contents, nil
}

func downloadFile(baseURL, remotePath, localPath string) error {
	url := fmt.Sprintf("%s/%s", baseURL, remotePath)

	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	out, err := os.Create(localPath)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	return err
}

func promptYesNo(question string) bool {
	fmt.Printf("%s (y/n) ", question)
	var response string
	fmt.Scanln(&response)
	response = strings.ToLower(strings.TrimSpace(response))
	return response == "y" || response == "yes"
}

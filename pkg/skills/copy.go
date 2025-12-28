package skills

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// CopyOptions contains options for copying skill resources
type CopyOptions struct {
	SkillName   string
	SkillsDir   string
	Destination string
	CopyConfigs bool
	CopyScripts bool
	CopyDocs    bool
	CopyAll     bool
	ListOnly    bool
	DryRun      bool
	Force       bool
}

// CopySkill copies skill resources to a target directory
func CopySkill(opts CopyOptions) error {
	skillPath := filepath.Join(opts.SkillsDir, opts.SkillName)

	// Validate skill exists
	if !dirExists(skillPath) {
		return fmt.Errorf("skill '%s' not found in %s", opts.SkillName, opts.SkillsDir)
	}

	// Get skill structure
	structure, err := GetSkillStructure(skillPath)
	if err != nil {
		return fmt.Errorf("failed to analyze skill structure: %w", err)
	}

	fmt.Printf("======================================\n")
	fmt.Printf("Skill Resource Copy Tool\n")
	fmt.Printf("======================================\n")
	fmt.Printf("Skill: %s\n", opts.SkillName)
	fmt.Printf("Destination: %s\n\n", opts.Destination)

	// List available resources
	fmt.Println("Available Resources:\n")

	configFiles := structure.ConfigFiles
	scriptFiles := structure.ScriptFiles
	docFiles := getDocFiles(skillPath)

	if len(configFiles) > 0 {
		fmt.Println("Configuration Files:")
		for _, cf := range configFiles {
			fmt.Printf("  - %s\n", cf)
		}
		fmt.Println()
	}

	if len(scriptFiles) > 0 {
		fmt.Println("Scripts:")
		for _, sf := range scriptFiles {
			fmt.Printf("  - scripts/%s\n", sf)
		}
		fmt.Println()
	}

	if len(docFiles) > 0 {
		fmt.Println("Documentation:")
		for _, df := range docFiles {
			fmt.Printf("  - %s\n", df)
		}
		fmt.Println()
	}

	// Exit if list only
	if opts.ListOnly {
		return nil
	}

	// Check if anything to copy
	if len(configFiles) == 0 && len(scriptFiles) == 0 && len(docFiles) == 0 {
		fmt.Printf("⚠ No copyable resources found in skill: %s\n", opts.SkillName)
		return nil
	}

	// Determine what to copy
	filesToCopy := []string{}

	if opts.CopyAll || opts.CopyConfigs {
		filesToCopy = append(filesToCopy, configFiles...)
	}

	if opts.CopyAll || opts.CopyDocs {
		filesToCopy = append(filesToCopy, docFiles...)
	}

	// Create destination directory if needed
	if !opts.DryRun && !dirExists(opts.Destination) {
		if !opts.Force {
			fmt.Printf("⚠ Destination directory does not exist: %s\n", opts.Destination)
			if !promptYesNo("Create it?") {
				fmt.Println("ℹ Aborted")
				return nil
			}
		}

		if err := os.MkdirAll(opts.Destination, 0755); err != nil {
			return fmt.Errorf("failed to create destination directory: %w", err)
		}
		fmt.Printf("✓ Created directory: %s\n", opts.Destination)
	}

	fmt.Printf("\n======================================\n")
	if opts.DryRun {
		fmt.Println("DRY RUN - No files will be copied")
	} else {
		fmt.Println("Copying Resources")
	}
	fmt.Printf("======================================\n\n")

	copiedCount := 0

	// Copy individual files
	for _, file := range filesToCopy {
		src := filepath.Join(skillPath, file)
		dest := filepath.Join(opts.Destination, file)

		if !fileExists(src) {
			continue
		}

		if opts.DryRun {
			fmt.Printf("ℹ Would copy: %s\n", file)
		} else {
			// Check if file exists
			if fileExists(dest) && !opts.Force {
				fmt.Printf("⚠ File exists: %s\n", file)
				if !promptYesNo("Overwrite?") {
					fmt.Printf("ℹ Skipped: %s\n", file)
					continue
				}
			}

			if err := copyFile(src, dest); err != nil {
				fmt.Printf("✗ Failed to copy %s: %v\n", file, err)
			} else {
				fmt.Printf("✓ Copied: %s\n", file)
				copiedCount++
			}
		}
	}

	// Copy scripts directory
	if (opts.CopyAll || opts.CopyScripts) && len(scriptFiles) > 0 {
		scriptsSource := filepath.Join(skillPath, "scripts")
		scriptsDest := filepath.Join(opts.Destination, "scripts")

		if opts.DryRun {
			fmt.Printf("ℹ Would copy: scripts/ directory (%d files)\n", len(scriptFiles))
		} else {
			// Check if scripts directory exists
			if dirExists(scriptsDest) && !opts.Force {
				fmt.Printf("⚠ Scripts directory exists: %s\n", scriptsDest)
				if !promptYesNo("Merge/overwrite?") {
					fmt.Println("ℹ Skipped: scripts/ directory")
				} else {
					if err := copyDir(scriptsSource, scriptsDest); err != nil {
						fmt.Printf("✗ Failed to copy scripts: %v\n", err)
					} else {
						// Make scripts executable
						makeScriptsExecutable(scriptsDest)
						fmt.Printf("✓ Copied: scripts/ directory (%d files)\n", len(scriptFiles))
						copiedCount++
					}
				}
			} else {
				if err := copyDir(scriptsSource, scriptsDest); err != nil {
					fmt.Printf("✗ Failed to copy scripts: %v\n", err)
				} else {
					makeScriptsExecutable(scriptsDest)
					fmt.Printf("✓ Copied: scripts/ directory (%d files)\n", len(scriptFiles))
					copiedCount++
				}
			}
		}
	}

	fmt.Printf("\n======================================\n")
	if opts.DryRun {
		fmt.Println("Dry run complete")
	} else {
		fmt.Printf("Copy complete: %d item(s)\n", copiedCount)
	}
	fmt.Printf("======================================\n")

	return nil
}

// Helper functions

func getDocFiles(skillPath string) []string {
	docs := []string{}
	docCandidates := []string{"examples.md", "reference.md", "README.md"}

	for _, doc := range docCandidates {
		if fileExists(filepath.Join(skillPath, doc)) {
			docs = append(docs, doc)
		}
	}

	return docs
}

func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	if err != nil {
		return err
	}

	// Preserve file permissions
	sourceInfo, err := os.Stat(src)
	if err != nil {
		return err
	}

	return os.Chmod(dst, sourceInfo.Mode())
}

func copyDir(src, dst string) error {
	// Create destination directory
	if err := os.MkdirAll(dst, 0755); err != nil {
		return err
	}

	// Read source directory
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		srcPath := filepath.Join(src, entry.Name())
		dstPath := filepath.Join(dst, entry.Name())

		if entry.IsDir() {
			// Recursively copy subdirectory
			if err := copyDir(srcPath, dstPath); err != nil {
				return err
			}
		} else {
			// Copy file
			if err := copyFile(srcPath, dstPath); err != nil {
				return err
			}
		}
	}

	return nil
}

func makeScriptsExecutable(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}

	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sh") {
			filePath := filepath.Join(dir, entry.Name())
			os.Chmod(filePath, 0755)
		}
	}
}

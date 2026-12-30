package scaffold

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gospecify/gospecify/internal/domain"
)

// UpgradeSkillsResult describes paths touched (or that would be touched) by an upgrade.
type UpgradeSkillsResult struct {
	// Paths lists files written (or that would be written in dry-run).
	Paths []string
	// Skipped lists files left untouched because they were edited or are not tracked in managed.json.
	Skipped []string
	DryRun  bool
}

// managedFile is a generated integration file and its slash-separated relative path.
type managedFile struct {
	RelPath string
	Content string
}

// IntegrationSkillRelPath returns the slash-separated relative path for a managed skill/command file.
func IntegrationSkillRelPath(integration domain.Integration, step string) string {
	name := NormalizeSkillDirName(step)
	switch integration.Layout {
	case domain.LayoutCommands:
		return filepath.ToSlash(filepath.Join(integration.SkillsRoot, name+".md"))
	default:
		return filepath.ToSlash(filepath.Join(integration.SkillsRoot, name, "SKILL.md"))
	}
}

// IntegrationSkillContent returns rendered content for a managed skill/command step.
func IntegrationSkillContent(integration domain.Integration, step, projectName, locale string) string {
	if integration.Layout == domain.LayoutCommands {
		return CommandContent(step, projectName, locale)
	}
	return SkillContent(step, projectName, locale)
}

// integrationFiles returns every file GoSpecify manages for the integration.
func integrationFiles(integration domain.Integration, projectName, locale string) []managedFile {
	files := make([]managedFile, 0, len(domain.SkillNames())+1)
	for _, step := range domain.SkillNames() {
		files = append(files, managedFile{
			RelPath: IntegrationSkillRelPath(integration, step),
			Content: IntegrationSkillContent(integration, step, projectName, locale),
		})
	}
	if integration.RulePath != "" {
		files = append(files, managedFile{
			RelPath: integration.RulePath,
			Content: RuleContent(projectName, locale),
		})
	}
	return files
}

// RunUpgradeSkills regenerates managed integration files for an existing project.
// Files edited since they were generated are skipped unless opts.Force is set.
// It never writes constitution.md, config.toml, or files under .specify/specs/.
func RunUpgradeSkills(opts domain.UpgradeSkillsOptions) (UpgradeSkillsResult, error) {
	result := UpgradeSkillsResult{DryRun: opts.DryRun}

	specifyDir := filepath.Join(opts.ProjectRoot, ".specify")
	if st, err := os.Stat(specifyDir); err != nil || !st.IsDir() {
		return result, fmt.Errorf(".specify not found in %s", opts.ProjectRoot)
	}

	projectName := opts.ProjectName
	if projectName == "" {
		projectName = filepath.Base(opts.ProjectRoot)
	}

	manifest, err := loadManagedManifest(opts.ProjectRoot)
	if err != nil {
		return result, err
	}

	// Classify everything before writing, so a read error leaves the project untouched.
	var toWrite []managedFile
	var tracked []string
	for _, file := range integrationFiles(opts.Integration, projectName, opts.Locale) {
		state, err := inspectManagedFile(opts.ProjectRoot, file, manifest.Files[file.RelPath])
		if err != nil {
			return result, err
		}
		switch {
		case state == fileCurrent:
			tracked = append(tracked, file.RelPath)
		case state == fileEdited && !opts.Force:
			result.Skipped = append(result.Skipped, file.RelPath)
		default:
			toWrite = append(toWrite, file)
			tracked = append(tracked, file.RelPath)
			result.Paths = append(result.Paths, file.RelPath)
		}
	}

	if opts.DryRun {
		return result, nil
	}

	for _, file := range toWrite {
		if err := writeFile(filepath.Join(opts.ProjectRoot, filepath.FromSlash(file.RelPath)), file.Content); err != nil {
			return result, err
		}
	}

	if err := updateManagedManifest(opts.ProjectRoot, tracked); err != nil {
		return result, err
	}
	return result, nil
}

type managedFileState int

const (
	fileOutdated managedFileState = iota // missing, or unchanged since GoSpecify generated it
	fileCurrent                          // already matches the content to be generated
	fileEdited                           // differs from the recorded hash, or has no recorded hash
)

func inspectManagedFile(projectRoot string, file managedFile, recordedHash string) (managedFileState, error) {
	data, err := os.ReadFile(filepath.Join(projectRoot, filepath.FromSlash(file.RelPath)))
	if os.IsNotExist(err) {
		return fileOutdated, nil
	}
	if err != nil {
		return fileEdited, fmt.Errorf("read %s: %w", file.RelPath, err)
	}

	// Git may check files out with CRLF on Windows; that is not a user edit.
	raw := string(data)
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	if normalized == file.Content {
		return fileCurrent, nil
	}
	if recordedHash != "" && (contentHash(raw) == recordedHash || contentHash(normalized) == recordedHash) {
		return fileOutdated, nil
	}
	return fileEdited, nil
}

func contentHash(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

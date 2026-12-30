package cli

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/gospecify/gospecify/internal/domain"
	"github.com/gospecify/gospecify/internal/guard"
	"github.com/gospecify/gospecify/internal/i18n"
	"github.com/gospecify/gospecify/internal/scaffold"
	"github.com/spf13/cobra"
)

func newUpgradeSkillsCmd() *cobra.Command {
	var dryRun, force bool

	cmd := &cobra.Command{
		Use:   "upgrade-skills",
		Short: "Regenerate managed skills/commands in an existing project",
		Long:  "Update only GoSpecify-managed skill, command, rule, and hook files for the project's configured integration. Does not modify constitution.md or .specify/specs/**. Files you edited are skipped; use --force to overwrite them and --dry-run to preview.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cwd, err := os.Getwd()
			if err != nil {
				return fmt.Errorf("%s", i18n.T("error.get_workdir", err.Error()))
			}

			projectRoot, err := domain.FindProjectRoot(cwd)
			if err != nil {
				return usageError("error.not_gospecify_project")
			}

			cfg, err := domain.LoadProjectConfig(projectRoot)
			if err != nil {
				return err
			}
			if strings.TrimSpace(cfg.DefaultIntegration) == "" {
				return usageError("error.upgrade_skills.missing_integration")
			}

			integration, err := domain.IntegrationByKey(cfg.DefaultIntegration)
			if err != nil {
				return usageError("error.unknown_integration", cfg.DefaultIntegration)
			}

			locale := i18n.ActiveLocale()
			opts := domain.UpgradeSkillsOptions{
				ProjectRoot: projectRoot,
				ProjectName: cfg.ProjectName,
				Integration: integration,
				Locale:      locale,
				DryRun:      dryRun,
				Force:       force,
			}

			logVerbose("project=%s integration=%s locale=%s dryRun=%v force=%v", projectRoot, integration.Key, locale, dryRun, force)

			result, err := scaffold.RunUpgradeSkills(opts)
			if err != nil {
				return err
			}

			printUpgradeSkillsResult(projectRoot, integration.Key, locale, result)
			printHooksNotice(projectRoot, integration, slices.Contains(result.Paths, guard.ListPath))
			return nil
		},
	}

	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "List files that would be updated without writing")
	cmd.Flags().BoolVar(&force, "force", false, "Overwrite edited managed files (never hooks.json or protected-paths)")

	return cmd
}

func printUpgradeSkillsResult(projectRoot, integrationKey, locale string, result scaffold.UpgradeSkillsResult) {
	if result.DryRun {
		fmt.Println(i18n.T("upgrade_skills.dry_run.title"))
	} else if len(result.Paths) > 0 {
		fmt.Println(i18n.T("upgrade_skills.success.title"))
	} else {
		fmt.Println(i18n.T("upgrade_skills.up_to_date"))
	}
	fmt.Println()
	fmt.Printf(i18n.T("upgrade_skills.success.directory")+"\n", projectRoot)
	fmt.Printf(i18n.T("upgrade_skills.success.integration")+"\n", integrationKey)
	fmt.Printf(i18n.T("upgrade_skills.success.locale")+"\n", locale)
	if result.DryRun {
		if len(result.Paths) == 0 {
			fmt.Println()
			fmt.Println(i18n.T("upgrade_skills.up_to_date"))
		}
		printFileList("upgrade_skills.dry_run.files", result.Paths)
		printFileList("upgrade_skills.dry_run.skipped", result.Skipped)
	} else {
		printFileList("upgrade_skills.success.files", result.Paths)
		printFileList("upgrade_skills.success.skipped", result.Skipped)
	}
	if len(result.Skipped) > 0 {
		fmt.Println(i18n.T("upgrade_skills.skipped.hint"))
	}
	if !result.DryRun && len(result.Paths) > 0 {
		fmt.Println()
		fmt.Println(i18n.T("upgrade_skills.success.hint"))
	}
}

func printFileList(titleKey string, paths []string) {
	if len(paths) == 0 {
		return
	}
	fmt.Println()
	fmt.Println(i18n.T(titleKey))
	for _, p := range paths {
		fmt.Printf(i18n.T("upgrade_skills.success.file_line")+"\n", p)
	}
}

// printHooksNotice explains how to activate the guard; showListHint is set when the list is new.
func printHooksNotice(projectRoot string, integration domain.Integration, showListHint bool) {
	if scaffold.HooksNotRegistered(projectRoot, integration) {
		fmt.Println()
		fmt.Println(i18n.T("guard.not_registered", integration.HooksPath))
		fmt.Print(scaffold.HooksContent(integration))
	}
	if showListHint {
		fmt.Println()
		fmt.Println(i18n.T("guard.list_hint", guard.ListPath))
	}
}

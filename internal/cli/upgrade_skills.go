package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/gospecify/gospecify/internal/domain"
	"github.com/gospecify/gospecify/internal/i18n"
	"github.com/gospecify/gospecify/internal/scaffold"
	"github.com/spf13/cobra"
)

func newUpgradeSkillsCmd() *cobra.Command {
	var dryRun bool

	cmd := &cobra.Command{
		Use:   "upgrade-skills",
		Short: "Regenerate managed skills/commands in an existing project",
		Long:  "Update only GoSpecify-managed skill or command files for the project's configured integration. Does not modify constitution.md or .specify/specs/**. Overwrites managed gospecify-* files; use --dry-run to preview.",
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
			}

			logVerbose("project=%s integration=%s locale=%s dryRun=%v", projectRoot, integration.Key, locale, dryRun)

			result, err := scaffold.RunUpgradeSkills(opts)
			if err != nil {
				return err
			}

			printUpgradeSkillsResult(projectRoot, integration.Key, locale, result)
			return nil
		},
	}

	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "List files that would be updated without writing")

	return cmd
}

func printUpgradeSkillsResult(projectRoot, integrationKey, locale string, result scaffold.UpgradeSkillsResult) {
	if result.DryRun {
		fmt.Println(i18n.T("upgrade_skills.dry_run.title"))
	} else {
		fmt.Println(i18n.T("upgrade_skills.success.title"))
	}
	fmt.Println()
	fmt.Printf(i18n.T("upgrade_skills.success.directory")+"\n", projectRoot)
	fmt.Printf(i18n.T("upgrade_skills.success.integration")+"\n", integrationKey)
	fmt.Printf(i18n.T("upgrade_skills.success.locale")+"\n", locale)
	fmt.Println()
	if result.DryRun {
		fmt.Println(i18n.T("upgrade_skills.dry_run.files"))
	} else {
		fmt.Println(i18n.T("upgrade_skills.success.files"))
	}
	for _, p := range result.Paths {
		fmt.Printf(i18n.T("upgrade_skills.success.file_line")+"\n", p)
	}
	if !result.DryRun {
		fmt.Println()
		fmt.Println(i18n.T("upgrade_skills.success.hint"))
	}
}

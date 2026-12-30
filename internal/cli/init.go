package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/AlecAivazis/survey/v2"
	"github.com/gospecify/gospecify/internal/config"
	"github.com/gospecify/gospecify/internal/domain"
	"github.com/gospecify/gospecify/internal/i18n"
	"github.com/gospecify/gospecify/internal/scaffold"
	"github.com/spf13/cobra"
)

func newInitCmd() *cobra.Command {
	var (
		here           bool
		force          bool
		nonInteractive bool
		integrationKey string
		featureSlug    string
	)

	cmd := &cobra.Command{
		Use:   "init [NAME]",
		Short: "Initialize a project with SDD structure",
		Long:  "Create .specify/ artifacts and install AI assistant integration files.",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := ""
			if len(args) > 0 {
				name = args[0]
			}

			if !nonInteractive && !cmd.Root().PersistentFlags().Changed("lang") {
				if err := resolveLanguageInteractive(); err != nil {
					return err
				}
			}

			if featureSlug == "" {
				featureSlug = domain.DefaultFeatureSlug
			}
			if err := domain.ValidateSlug(featureSlug); err != nil {
				return usageError("error.invalid_feature_slug", err.Error())
			}

			cwd, err := os.Getwd()
			if err != nil {
				return fmt.Errorf("%s", i18n.T("error.get_workdir", err.Error()))
			}

			targetDir, projectName, err := domain.ResolveTargetDir(cwd, name, here)
			if err != nil {
				return mapResolveTargetError(err)
			}

			integration, err := resolveIntegration(integrationKey, nonInteractive)
			if err != nil {
				return err
			}

			opts := domain.InitOptions{
				ProjectName:    projectName,
				TargetDir:      targetDir,
				Integration:    integration,
				Force:          force,
				NonInteractive: nonInteractive,
				FeatureSlug:    featureSlug,
				Locale:         i18n.ActiveLocale(),
			}

			logVerbose("target=%s integration=%s feature=%s", targetDir, integration.Key, featureSlug)

			if err := scaffold.RunInit(opts); err != nil {
				if strings.Contains(err.Error(), "already exists") {
					path := strings.Fields(err.Error())[0]
					return usageError("error.specify_exists", path)
				}
				return err
			}

			printSuccess(projectName, targetDir, integration.Key, featureSlug)
			printHooksNotice(targetDir, integration, integration.HooksPath != "")
			return nil
		},
	}

	cmd.Flags().BoolVar(&here, "here", false, "Initialize in the current directory")
	cmd.Flags().BoolVar(&force, "force", false, "Overwrite managed files")
	cmd.Flags().BoolVar(&nonInteractive, "non-interactive", false, "Disable prompts (requires --integration)")
	cmd.Flags().StringVar(&integrationKey, "integration", "", "AI assistant integration key")
	cmd.Flags().StringVar(&featureSlug, "feature", domain.DefaultFeatureSlug, "Initial feature slug")

	return cmd
}

func mapResolveTargetError(err error) error {
	msg := err.Error()
	switch {
	case strings.Contains(msg, "cannot pass NAME with --here"):
		return usageError("error.cannot_name_with_here")
	case strings.Contains(msg, "cannot infer project name"):
		return usageError("error.cannot_infer_project_name")
	case strings.Contains(msg, "current directory name is not a valid"):
		return usageError("error.invalid_directory_slug", strings.TrimPrefix(msg, "current directory name is not a valid project slug: "))
	case strings.Contains(msg, "project NAME is required"):
		return usageError("error.name_required")
	case strings.Contains(msg, "invalid project name"):
		return usageError("error.invalid_project_name", strings.TrimPrefix(msg, "invalid project name: "))
	default:
		return &UsageError{Msg: msg}
	}
}

func resolveIntegration(key string, nonInteractive bool) (domain.Integration, error) {
	if key != "" {
		integration, err := domain.IntegrationByKey(key)
		if err != nil {
			return domain.Integration{}, usageError("error.unknown_integration", key)
		}
		return integration, nil
	}
	if nonInteractive {
		return domain.Integration{}, usageError("error.integration_required")
	}

	options := domain.AllIntegrations()
	labels := make([]string, len(options))
	for i, opt := range options {
		labels[i] = fmt.Sprintf("%s (%s)", opt.DisplayName, opt.Key)
	}

	var selected string
	prompt := &survey.Select{
		Message: i18n.T("init.prompt.select_integration"),
		Options: labels,
	}
	if err := survey.AskOne(prompt, &selected); err != nil {
		return domain.Integration{}, usageError("error.integration_cancelled")
	}

	for i, label := range labels {
		if label == selected {
			return options[i], nil
		}
	}
	return domain.Integration{}, usageError("error.invalid_selection")
}

func resolveLanguageInteractive() error {
	options := i18n.LanguageOptions()
	labels := make([]string, len(options))
	codes := make([]string, len(options))
	for i, opt := range options {
		labels[i] = opt.Label
		codes[i] = opt.Code
	}

	var selected string
	prompt := &survey.Select{
		Message: i18n.T("init.prompt.select_language"),
		Options: labels,
	}
	if err := survey.AskOne(prompt, &selected); err != nil {
		return usageError("error.language_cancelled")
	}

	var code string
	for i, label := range labels {
		if label == selected {
			code = codes[i]
			break
		}
	}
	if code == "" {
		return usageError("error.invalid_selection")
	}

	if err := i18n.SetLocale(code); err != nil {
		return err
	}
	i18n.SetSource("config")

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	cfg.Lang = code
	return config.Save(cfg)
}

func printSuccess(projectName, targetDir, integrationKey, featureSlug string) {
	fmt.Println(i18n.T("init.success.title"))
	fmt.Println()
	fmt.Printf(i18n.T("init.success.project")+"\n", projectName)
	fmt.Printf(i18n.T("init.success.directory")+"\n", targetDir)
	fmt.Printf(i18n.T("init.success.integration")+"\n", integrationKey)
	fmt.Printf(i18n.T("init.success.feature")+"\n", featureSlug)
	fmt.Println()
	fmt.Println(i18n.T("init.success.next_steps"))
	fmt.Println(i18n.T("init.success.step1"))
	fmt.Printf(i18n.T("init.success.step2")+"\n", featureSlug)
	fmt.Printf(i18n.T("init.success.step3")+"\n", featureSlug)
	fmt.Printf(i18n.T("init.success.step4")+"\n", featureSlug)
	fmt.Println(i18n.T("init.success.step5"))
	fmt.Println(i18n.T("init.success.step6"))
}

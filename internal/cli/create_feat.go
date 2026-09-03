package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/AlecAivazis/survey/v2"
	"github.com/gospecify/gospecify/internal/domain"
	"github.com/gospecify/gospecify/internal/i18n"
	"github.com/gospecify/gospecify/internal/scaffold"
	"github.com/spf13/cobra"
)

func newCreateFeatCmd() *cobra.Command {
	var (
		featureName    string
		force          bool
		nonInteractive bool
	)

	cmd := &cobra.Command{
		Use:   "create-feat",
		Short: "Add a new feature scaffold to an existing project",
		Long:  "Create .specify/specs/feature-<name>/ with spec.md, plan.md, and tasks.md in an initialized project.",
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

			name := featureName
			if name == "" {
				if nonInteractive {
					return usageError("error.feature_name_required")
				}
				name, err = promptFeatureName()
				if err != nil {
					return err
				}
			}

			slug, err := domain.BuildFeatureSlug(name)
			if err != nil {
				return usageError("error.invalid_feature_name", err.Error())
			}

			opts := domain.CreateFeatureOptions{
				ProjectRoot: projectRoot,
				FeatureSlug: slug,
				Locale:      i18n.ActiveLocale(),
				Force:       force,
			}

			logVerbose("project=%s feature=%s", projectRoot, slug)

			if err := scaffold.RunCreateFeature(opts); err != nil {
				if strings.Contains(err.Error(), "already exists") {
					return usageError("error.feature_exists", filepathRelFeature(projectRoot, slug))
				}
				return err
			}

			printCreateFeatSuccess(projectRoot, slug)
			return nil
		},
	}

	cmd.Flags().StringVarP(&featureName, "feature", "f", "", "Feature name (prefix feature- added automatically)")
	cmd.Flags().BoolVar(&force, "force", false, "Overwrite managed feature files if they exist")
	cmd.Flags().BoolVar(&nonInteractive, "non-interactive", false, "Disable prompts (requires --feature)")

	return cmd
}

func promptFeatureName() (string, error) {
	var name string
	prompt := &survey.Input{
		Message: i18n.T("create_feat.prompt.feature_name"),
		Help:    i18n.T("create_feat.prompt.feature_name_help"),
	}
	if err := survey.AskOne(prompt, &name); err != nil {
		return "", usageError("error.feature_cancelled")
	}
	return name, nil
}

func filepathRelFeature(projectRoot, slug string) string {
	return ".specify/specs/" + slug
}

func printCreateFeatSuccess(projectRoot, slug string) {
	fmt.Println(i18n.T("create_feat.success.title"))
	fmt.Println()
	fmt.Printf(i18n.T("create_feat.success.directory")+"\n", projectRoot)
	fmt.Printf(i18n.T("create_feat.success.feature")+"\n", slug)
	fmt.Println()
	fmt.Println(i18n.T("create_feat.success.next_steps"))
	fmt.Printf(i18n.T("create_feat.success.step1")+"\n", slug)
	fmt.Printf(i18n.T("create_feat.success.step2")+"\n", slug)
	fmt.Printf(i18n.T("create_feat.success.step3")+"\n", slug)
	fmt.Println(i18n.T("create_feat.success.step4"))
	fmt.Println(i18n.T("create_feat.success.step5"))
}

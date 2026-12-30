package cli

import (
	"errors"
	"fmt"
	"os"

	"github.com/gospecify/gospecify/internal/config"
	"github.com/gospecify/gospecify/internal/i18n"
	"github.com/spf13/cobra"
)

var verbose bool
var langFlag string

// Execute runs the root command.
func Execute() error {
	return newRootCmd().Execute()
}

// ExitCode maps errors to process exit codes.
func ExitCode(err error) int {
	if err == nil {
		return 0
	}
	var usageErr *UsageError
	if errors.As(err, &usageErr) {
		return 1
	}
	return 2
}

// UsageError indicates invalid CLI usage (exit 1).
type UsageError struct {
	Msg string
}

func (e *UsageError) Error() string {
	return e.Msg
}

func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:           "gospecify",
		Short:         "Spec-Driven Development scaffolding CLI",
		Long:          "GoSpecify initializes projects with SDD structure (.specify/) and AI assistant integrations.",
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			return applyLocale(langFlag)
		},
	}

	root.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Enable verbose logging")
	root.PersistentFlags().StringVar(&langFlag, "lang", "", "CLI language (en, es, pt)")
	root.Version = Version()
	root.SetVersionTemplate("gospecify {{.Version}}\n")
	root.AddCommand(newInitCmd())
	root.AddCommand(newCreateFeatCmd())
	root.AddCommand(newUpgradeSkillsCmd())
	root.AddCommand(newIntegrationCmd())
	root.AddCommand(newLangCmd())
	root.AddCommand(newGuardCmd())

	return root
}

func applyLocale(flagLang string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	code, src, err := i18n.ResolveLang(flagLang, cfg.Lang)
	if err != nil {
		return usageError("error.invalid_lang", flagLang)
	}
	if err := i18n.SetLocale(code); err != nil {
		return err
	}
	i18n.SetSource(src)
	return nil
}

func logVerbose(format string, args ...any) {
	if verbose {
		fmt.Fprintf(os.Stderr, "debug: "+format+"\n", args...)
	}
}

// ErrorPrefix returns localized error prefix for main.
func ErrorPrefix() string {
	return i18n.T("error.prefix")
}

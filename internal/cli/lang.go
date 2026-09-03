package cli

import (
	"fmt"

	"github.com/gospecify/gospecify/internal/config"
	"github.com/gospecify/gospecify/internal/i18n"
	"github.com/spf13/cobra"
)

func newLangCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "lang",
		Short: "Manage CLI language preference",
	}

	cmd.AddCommand(newLangSetCmd())
	cmd.AddCommand(newLangShowCmd())
	return cmd
}

func newLangSetCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "set <code>",
		Short: "Save language preference (en, es, pt)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			code, err := i18n.NormalizeCode(args[0])
			if err != nil {
				return usageError("error.invalid_lang", args[0])
			}

			cfg, err := config.Load()
			if err != nil {
				return err
			}
			cfg.Lang = code
			if err := config.Save(cfg); err != nil {
				return err
			}

			if err := i18n.SetLocale(code); err != nil {
				return err
			}
			i18n.SetSource("config")

			fmt.Println(i18n.T("lang.set.success", code))
			return nil
		},
	}
	return cmd
}

func newLangShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show",
		Short: "Show active language and source",
		RunE: func(cmd *cobra.Command, args []string) error {
			code := i18n.ActiveLocale()
			src := i18n.SourceLabel(i18n.ActiveSource())
			fmt.Println(i18n.T("lang.show.active", code, src))
			return nil
		},
	}
}

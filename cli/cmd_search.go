package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) searchCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "search <query>",
		Short: "Search projects by title, description, or part",
		Long: `Search the Nand to Tetris project list for entries whose title,
description, or part (Hardware/Software) contain the given query
(case-insensitive substring match).

Examples:
  n2t search compiler
  n2t search hardware
  n2t search "virtual machine"`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			query := args[0]
			n := a.effectiveLimit(0)
			a.progressf("searching projects for %q...", query)
			results, err := a.client.Search(cmd.Context(), query, n)
			if err != nil {
				a.progressf("warning: %v (searching cached data)", err)
			}
			return a.renderOrEmpty(results, len(results))
		},
	}
	return cmd
}

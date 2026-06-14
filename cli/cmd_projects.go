package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) projectsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "projects",
		Short: "List all twelve course projects",
		Long: `List the twelve projects of the Nand to Tetris course.

Projects 1-6 belong to Part I (Hardware) and cover boolean logic,
arithmetic, memory, machine language, CPU design, and the assembler.
Projects 7-12 belong to Part II (Software) and cover the VM translator,
high-level language, compiler, and operating system.`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			n := a.effectiveLimit(0)
			a.progressf("loading nand2tetris projects...")
			projects, err := a.client.Projects(cmd.Context(), n)
			if err != nil {
				// ping failure: still render the static data, don't abort
				a.progressf("warning: %v (serving cached data)", err)
			}
			return a.renderOrEmpty(projects, len(projects))
		},
	}
	return cmd
}

package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func (a *App) listCmd() *cobra.Command {
	var offset int

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List MathNet olympiad math problems",
		RunE: func(cmd *cobra.Command, _ []string) error {
			limit := a.effectiveLimit(50)
			a.progressf("fetching %d problems from offset %d...", limit, offset)
			problems, total, err := a.client.List(cmd.Context(), offset, limit)
			if err != nil {
				return mapFetchErr(err)
			}
			a.progressf("total problems in dataset: %d", total)
			_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "")
			return a.renderOrEmpty(problems, len(problems))
		},
	}

	cmd.Flags().IntVar(&offset, "offset", 0, "row offset to start from")
	return cmd
}

package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) questionsCmd() *cobra.Command {
	var sort string
	var pages int
	cmd := &cobra.Command{
		Use:   "questions",
		Short: "List questions from SegmentFault",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			limit := a.effectiveLimit(0)
			if pages <= 0 {
				pages = 1
			}
			qs, err := a.client.Questions(cmd.Context(), sort, pages, limit)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(qs, len(qs))
		},
	}
	cmd.Flags().StringVarP(&sort, "sort", "s", "newest", "sort order: newest|votes|unanswered")
	cmd.Flags().IntVarP(&pages, "pages", "p", 1, "number of pages to fetch (~30 items per page)")
	return cmd
}

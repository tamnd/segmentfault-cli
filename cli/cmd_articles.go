package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) articlesCmd() *cobra.Command {
	var sort string
	var pages int
	cmd := &cobra.Command{
		Use:   "articles",
		Short: "List articles from SegmentFault",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			limit := a.effectiveLimit(0)
			if pages <= 0 {
				pages = 1
			}
			arts, err := a.client.Articles(cmd.Context(), sort, pages, limit)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(arts, len(arts))
		},
	}
	cmd.Flags().StringVarP(&sort, "sort", "s", "newest", "sort order: newest|votes|hot|activity")
	cmd.Flags().IntVarP(&pages, "pages", "p", 1, "number of pages to fetch (~20 items per page)")
	return cmd
}

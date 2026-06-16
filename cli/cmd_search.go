package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func (a *App) searchCmd() *cobra.Command {
	var searchType string
	var pages int
	cmd := &cobra.Command{
		Use:   "search <query>",
		Short: "Search questions and articles on SegmentFault",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			q := args[0]
			if q == "" {
				return codeError(exitUsage, fmt.Errorf("query cannot be empty"))
			}
			limit := a.effectiveLimit(0)
			if pages <= 0 {
				pages = 1
			}
			results, err := a.client.Search(cmd.Context(), q, searchType, pages, limit)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(results, len(results))
		},
	}
	cmd.Flags().StringVarP(&searchType, "type", "t", "", "filter type: question|article|user|tag|blog (default: all)")
	cmd.Flags().IntVarP(&pages, "pages", "p", 1, "number of pages to fetch")
	return cmd
}

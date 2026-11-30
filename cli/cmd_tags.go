package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) tagsCmd() *cobra.Command {
	var tagType string
	var pages int
	cmd := &cobra.Command{
		Use:   "tags",
		Short: "List tags from SegmentFault",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			limit := a.effectiveLimit(0)
			if pages <= 0 {
				pages = 1
			}
			tags, err := a.client.Tags(cmd.Context(), tagType, pages, limit)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(tags, len(tags))
		},
	}
	cmd.Flags().StringVarP(&tagType, "type", "t", "hot", "tag listing type: hot|new|name")
	cmd.Flags().IntVarP(&pages, "pages", "p", 1, "number of pages to fetch (~20 tags per page)")
	return cmd
}

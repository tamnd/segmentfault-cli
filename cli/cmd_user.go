package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/tamnd/segmentfault-cli/segmentfault"
)

func (a *App) userCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "user <username>",
		Short: "Show a SegmentFault user profile",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			username := args[0]
			if username == "" {
				return codeError(exitUsage, fmt.Errorf("username cannot be empty"))
			}
			u, err := a.client.User(cmd.Context(), username)
			if err != nil {
				return mapFetchErr(err)
			}
			if u == nil {
				return codeError(exitNoData, nil)
			}
			return a.renderOrEmpty([]*segmentfault.User{u}, 1)
		},
	}
	return cmd
}

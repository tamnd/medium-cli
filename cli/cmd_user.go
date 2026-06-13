package cli

import (
	"strings"

	"github.com/spf13/cobra"
)

func (a *App) userCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "user <username>",
		Short: "Recent posts by a Medium user",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			username := args[0]
			n := a.effectiveLimit(10)
			a.progressf("fetching posts for @%s...", strings.TrimPrefix(username, "@"))
			posts, err := a.client.UserPosts(cmd.Context(), username, n)
			if err != nil {
				return codeError(exitError, err)
			}
			return a.renderOrEmpty(posts, len(posts))
		},
	}
}

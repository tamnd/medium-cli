package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) tagCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "tag <tag>",
		Short: "Recent posts tagged with a keyword",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			tag := args[0]
			n := a.effectiveLimit(10)
			a.progressf("fetching posts for tag %q...", tag)
			posts, err := a.client.TagPosts(cmd.Context(), tag, n)
			if err != nil {
				return codeError(exitError, err)
			}
			return a.renderOrEmpty(posts, len(posts))
		},
	}
}

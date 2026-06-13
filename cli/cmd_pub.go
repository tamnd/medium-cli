package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) pubCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "pub <publication>",
		Short: "Recent posts from a Medium publication",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			pub := args[0]
			n := a.effectiveLimit(10)
			a.progressf("fetching posts for publication %q...", pub)
			posts, err := a.client.PubPosts(cmd.Context(), pub, n)
			if err != nil {
				return codeError(exitError, err)
			}
			return a.renderOrEmpty(posts, len(posts))
		},
	}
}

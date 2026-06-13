package cli

import (
	"github.com/spf13/cobra"
	"github.com/tamnd/medium-cli/medium"
)

var topTags = []string{
	"programming",
	"python",
	"machine-learning",
	"javascript",
	"data-science",
	"artificial-intelligence",
	"technology",
	"startup",
}

func (a *App) topCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "top",
		Short: "List top tech tags on Medium",
		RunE: func(cmd *cobra.Command, _ []string) error {
			tags := make([]medium.Tag, len(topTags))
			for i, name := range topTags {
				tags[i] = medium.Tag{
					Rank: i + 1,
					Name: name,
					URL:  "https://medium.com/tag/" + name,
				}
			}
			return a.render(tags)
		},
	}
}

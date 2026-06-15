package medium

import (
	"context"

	"github.com/tamnd/any-cli/kit"
)

func init() { kit.Register(Domain{}) }

// Domain is the medium kit driver. It carries no state; the per-run Client is
// built by the factory Register hands kit.
type Domain struct{}

// Info describes the scheme, the hostnames a pasted link is matched against,
// and the identity reused for the binary's help and version.
func (Domain) Info() kit.DomainInfo {
	return kit.DomainInfo{
		Scheme: "medium",
		Hosts:  []string{Host},
		Identity: kit.Identity{
			Binary: "medium",
			Short:  "A command line for Medium articles.",
			Long: `A command line for Medium articles.

Fetch Medium posts by topic, author, or publication via RSS. No API key required.`,
			Site: "https://" + Host,
			Repo: "https://github.com/tamnd/medium-cli",
		},
	}
}

// Register installs the client factory and every operation onto app.
func (Domain) Register(app *kit.App) {
	app.SetClient(newClient)

	// feed: list articles for a topic tag.
	kit.Handle(app, kit.OpMeta{
		Name:    "feed",
		Group:   "read",
		List:    true,
		URIType: "post",
		Summary: "List Medium articles by topic tag",
		Args:    []kit.Arg{{Name: "topic", Help: "topic tag (e.g. technology, programming)", Optional: true}},
	}, feedCmd)
}

func newClient(_ context.Context, cfg kit.Config) (any, error) {
	dcfg := DefaultConfig()
	if cfg.UserAgent != "" {
		dcfg.UserAgent = cfg.UserAgent
	}
	if cfg.Rate > 0 {
		dcfg.Rate = cfg.Rate
	}
	if cfg.Retries > 0 {
		dcfg.Retries = cfg.Retries
	}
	if cfg.Timeout > 0 {
		dcfg.Timeout = cfg.Timeout
	}
	return NewClient(dcfg), nil
}

type feedIn struct {
	Topic  string  `kit:"arg" help:"topic tag (e.g. technology, programming)"`
	Limit  int     `kit:"flag,inherit" help:"max results"`
	Client *Client `kit:"inject"`
}

func feedCmd(ctx context.Context, in feedIn, emit func(*Post) error) error {
	topic := in.Topic
	if topic == "" {
		topic = "technology"
	}
	posts, err := in.Client.TagPosts(ctx, topic, in.Limit)
	if err != nil {
		return err
	}
	for i := range posts {
		if err := emit(&posts[i]); err != nil {
			return err
		}
	}
	return nil
}

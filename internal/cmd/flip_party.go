package cmd

import (
	"context"
	"errors"
	"fmt"

	"github.com/charmingruby/erebor/discord/api"

	"github.com/charmingruby/alomobot/internal/app"
	"github.com/charmingruby/alomobot/internal/cmd/template"
	"github.com/charmingruby/alomobot/internal/format"
)

func (c *cmd) flipParty() api.Command {
	const (
		benchParam   = "bench"
		partyPattern = `**Party** (6/6)
%s
`
		benchPattern = `
**Bench** (%d)
%s`
	)

	return api.Command{
		Name:        "flip",
		Description: "Flips a random Pokémon party",
		Parameters: []api.Parameter{
			{
				Type:        api.ParameterInteger,
				Name:        benchParam,
				Description: "Number of reserve Pokémon to include",
				MinValue:    new(0.0),
				MaxValue:    float64(app.MaxBenchSize),
			},
		},
		Handler: func(ctx context.Context, i api.Interaction) (api.Response, error) {
			filter := app.FlipPartyFilter{
				Bench: int(i.Integer(benchParam)),
			}

			party, bench, err := c.app.FlipParty(ctx, filter)
			if errors.Is(err, app.ErrInvalidBenchSize) {
				return api.Response{Content: err.Error()}, nil
			}

			if err != nil {
				return api.Response{}, err
			}

			content := fmt.Sprintf(partyPattern, format.List(party))

			sprites := make([]string, 0, len(party))

			for _, p := range party {
				sprites = append(sprites, p.SpriteURL)
			}

			if len(bench) > 0 {
				content += fmt.Sprintf(benchPattern, len(bench), format.List(bench))
			}

			return api.Response{
				Content:   template.Flip("party", content),
				ImageURLs: sprites,
			}, nil
		},
	}
}

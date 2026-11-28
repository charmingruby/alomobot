package cmd

import (
	"context"
	"errors"
	"fmt"

	"github.com/charmingruby/erebor/discord/api"

	"github.com/charmingruby/alomobot/internal/app"
	"github.com/charmingruby/alomobot/internal/cmd/template"
	"github.com/charmingruby/alomobot/internal/core/prize"
	"github.com/charmingruby/alomobot/internal/core/prize/catalog"
)

func (c *cmd) rollPrize() api.Command {
	const (
		placementParam = "placement"
		playerParam    = "player"
		catalogParam   = "catalog"
		choiceParam    = "choice"
	)

	choices := make([]api.Choice, 0, len(catalog.Catalogs))

	for id := range catalog.Catalogs {
		choices = append(choices, api.Choice{
			Name:  string(id),
			Value: string(id),
		})
	}

	return api.Command{
		Name:        "roll",
		Description: "Draws one podium placement's complete free prize allocation; no state is saved",
		Parameters: []api.Parameter{
			{
				Type:        api.ParameterInteger,
				Name:        placementParam,
				Required:    true,
				Description: "Podium placement (controls eligibility and number of draws)",
				Choices: []api.Choice{
					{
						Name:  "Champion",
						Value: int(prize.FirstPlace),
					},
					{
						Name:  "Runner-up",
						Value: int(prize.SecondPlace),
					},
					{
						Name:  "Third",
						Value: int(prize.ThirdPlace),
					},
				},
			},
			{
				Type:        api.ParameterString,
				Name:        playerParam,
				Description: "Player label for the result",
				MaxLength:   64,
			},
			{
				Type:        api.ParameterString,
				Name:        choiceParam,
				Description: "Champion's guaranteed Pokémon name, e.g. Scizor; omit to list options",
				MaxLength:   80,
			},
			{
				Type:        api.ParameterString,
				Name:        catalogParam,
				Description: fmt.Sprintf("Registered prize catalog (default: %s)", catalog.DefaultCatalog),
				MaxLength:   80,
				Choices:     choices,
			},
		},
		Handler: func(ctx context.Context, i api.Interaction) (api.Response, error) {
			result, err := c.app.RollPrize(ctx, app.RollPrizeFilter{
				Catalog:   i.String(catalogParam),
				Player:    i.String(playerParam),
				Placement: prize.Placement(i.Integer(placementParam)),
				Choice:    i.String(choiceParam),
			})

			if errors.Is(err, app.ErrPrizeCatalogNotFound) {
				return api.Response{
					Content: "Prize catalog not found. Select one of the available catalogs.",
				}, nil
			}

			if errors.Is(err, prize.ErrInvalidPrize) {
				return api.Response{
					Content: err.Error(),
				}, nil
			}

			if err != nil {
				return api.Response{}, err
			}

			return api.Response{
				Content: template.PrizeResults(result.Catalog, result.Result),
			}, nil
		},
	}
}

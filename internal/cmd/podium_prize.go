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

func (c *cmd) podiumPrize() api.Command {
	const (
		firstParam   = "first"
		secondParam  = "second"
		thirdParam   = "third"
		catalogParam = "catalog"
		choiceParam  = "choice"
	)

	choices := make([]api.Choice, 0, len(catalog.Catalogs))

	for id := range catalog.Catalogs {
		choices = append(choices, api.Choice{
			Name:  string(id),
			Value: string(id),
		})
	}

	return api.Command{
		Name:        "podium",
		Description: "Draws all three placements' prizes at once; does not register the podium",
		Parameters: []api.Parameter{
			{
				Type:        api.ParameterString,
				Name:        firstParam,
				Required:    true,
				Description: "Champion's name",
				MaxLength:   64,
			},
			{
				Type:        api.ParameterString,
				Name:        secondParam,
				Required:    true,
				Description: "Runner-up's name",
				MaxLength:   64,
			},
			{
				Type:        api.ParameterString,
				Name:        thirdParam,
				Required:    true,
				Description: "Third-place player's name",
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
			result, err := c.app.PodiumPrize(ctx, app.PodiumPrizeFilter{
				Catalog: i.String(catalogParam),
				First:   i.String(firstParam),
				Second:  i.String(secondParam),
				Third:   i.String(thirdParam),
				Choice:  i.String(choiceParam),
			})

			if errors.Is(err, app.ErrPrizeCatalogNotFound) {
				return api.Response{
					Content: "Prize catalog not found. Select one of the available catalogs.",
				}, nil
			}

			if errors.Is(err, app.ErrInvalidPrizePodium) {
				return api.Response{
					Content: err.Error(),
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
				Content: template.PrizeResults(result.Catalog, result.Placements...),
			}, nil
		},
	}
}

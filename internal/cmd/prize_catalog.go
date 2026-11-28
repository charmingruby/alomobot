package cmd

import (
	"context"
	"errors"
	"fmt"

	"github.com/charmingruby/erebor/discord/api"

	"github.com/charmingruby/alomobot/internal/app"
	"github.com/charmingruby/alomobot/internal/cmd/template"
	"github.com/charmingruby/alomobot/internal/core/prize/catalog"
)

func (c *cmd) prizeCatalog() api.Command {
	const catalogParam = "catalog"

	choices := make([]api.Choice, 0, len(catalog.Catalogs))

	for id := range catalog.Catalogs {
		choices = append(choices, api.Choice{
			Name:  string(id),
			Value: string(id),
		})
	}

	return api.Command{
		Name:        "catalog",
		Description: "Shows the current prize pools, odds and preparation guarantees",
		Parameters: []api.Parameter{
			{
				Type:        api.ParameterString,
				Name:        catalogParam,
				Description: fmt.Sprintf("Registered prize catalog (default: %s)", catalog.DefaultCatalog),
				MaxLength:   80,
				Choices:     choices,
			},
		},
		Handler: func(ctx context.Context, i api.Interaction) (api.Response, error) {
			selected, err := c.app.PrizeCatalog(ctx, i.String(catalogParam))
			if errors.Is(err, app.ErrPrizeCatalogNotFound) {
				return api.Response{
					Content: "Prize catalog not found. Select one of the available catalogs.",
				}, nil
			}

			if err != nil {
				return api.Response{}, err
			}

			return api.Response{
				Content: template.PrizeCatalog(selected),
			}, nil
		},
	}
}

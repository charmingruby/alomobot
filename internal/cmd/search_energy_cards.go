package cmd

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/charmingruby/erebor/discord/api"

	"github.com/charmingruby/alomobot/internal/app"
	"github.com/charmingruby/alomobot/internal/cmd/template"
	"github.com/charmingruby/alomobot/internal/core/booster"
	"github.com/charmingruby/alomobot/internal/core/booster/set"
)

func (c *cmd) searchEnergyCards() api.Command {
	const (
		setParam    = "set"
		nameParam   = "name"
		rarityParam = "rarity"
		pageParam   = "page"
	)

	setChoices := make([]api.Choice, 0, len(set.Sets))

	for name := range set.Sets {
		setChoices = append(setChoices, api.Choice{
			Name:  string(name),
			Value: string(name),
		})
	}

	rarityChoices := make([]api.Choice, 0, len(booster.Rarities))

	for _, rarity := range booster.Rarities {
		rarityChoices = append(rarityChoices, api.Choice{
			Name:  string(rarity),
			Value: string(rarity),
		})
	}

	return api.Command{
		Name:        "energy",
		Description: "Lists or reads Energy cards and their effects",
		Parameters: []api.Parameter{
			{
				Type:        api.ParameterString,
				Name:        setParam,
				Description: "Set to browse",
				Required:    true,
				Choices:     setChoices,
			},
			{
				Type:        api.ParameterString,
				Name:        nameParam,
				Description: "Exact card name to read; omit to list cards",
			},
			{
				Type:        api.ParameterString,
				Name:        rarityParam,
				Description: "Card rarity; omit to show all rarities",
				Choices:     rarityChoices,
			},
			{
				Type:        api.ParameterInteger,
				Name:        pageParam,
				Description: "Page number (25 cards per page); ignored when reading a named card",
				MinValue:    new(1.0),
			},
		},
		Handler: func(ctx context.Context, i api.Interaction) (api.Response, error) {
			result, err := c.app.SearchEnergyCards(ctx, app.SearchEnergyCardsFilter{
				Set:    i.String(setParam),
				Name:   i.String(nameParam),
				Rarity: booster.Rarity(i.String(rarityParam)),
				Page:   int(i.Integer(pageParam)),
			})

			switch {
			case errors.Is(err, app.ErrSetNotFound):
				return api.Response{Content: "Set not found. Select one of the available sets."}, nil
			case errors.Is(err, app.ErrEnergyCardNotFound):
				return api.Response{Content: "Card not found with these filters. Omit `name` to list the available cards."}, nil
			case errors.Is(err, app.ErrEnergyCardPageNotFound):
				return api.Response{Content: "Page not found. Use `page:1` to see the available pages."}, nil
			case err != nil:
				return api.Response{}, err
			}

			if result.Total == 0 {
				return api.Response{Content: fmt.Sprintf("No Energy cards found for these filters in **%s**.", result.Set)}, nil
			}

			if result.Detailed {
				return api.Response{
					Content: fmt.Sprintf("🃏 **%s** — Energy\n\n%s", result.Set, result.Cards[0].Render()),
				}, nil
			}

			parameters := []string{fmt.Sprintf("Set `%s`", result.Set)}

			if rarity := i.String(rarityParam); rarity != "" {
				parameters = append(parameters, fmt.Sprintf("Rarity `%s`", rarity))
			}

			return api.Response{
				Content: template.SearchCards(strings.Join(parameters, " • "), result.Cards, result.Total, result.Page, result.Pages, 25),
			}, nil
		},
	}
}

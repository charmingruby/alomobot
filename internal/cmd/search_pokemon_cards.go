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
	"github.com/charmingruby/alomobot/internal/core/pkmn"
	"github.com/charmingruby/alomobot/internal/format"
)

func (c *cmd) searchPokemonCards() api.Command {
	const (
		setParam    = "set"
		nameParam   = "name"
		rarityParam = "rarity"
		pageParam   = "page"
		typeParam   = "type"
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

	typeChoices := make([]api.Choice, 0, len(pkmn.Types))

	for _, kind := range pkmn.Types {
		typeChoices = append(typeChoices, api.Choice{
			Name:  format.Capitalize(kind.String()),
			Value: kind.String(),
		})
	}

	return api.Command{
		Name:        "pokemon",
		Description: "Lists or reads Pokémon cards, filtered by rarity and typing",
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
			{
				Type:        api.ParameterString,
				Name:        typeParam,
				Description: "Pokémon typing; matches either primary or secondary type",
				Choices:     typeChoices,
			},
		},
		Handler: func(ctx context.Context, i api.Interaction) (api.Response, error) {
			result, err := c.app.SearchPokemonCards(ctx, app.SearchPokemonCardsFilter{
				Set:    i.String(setParam),
				Name:   i.String(nameParam),
				Rarity: booster.Rarity(i.String(rarityParam)),
				Page:   int(i.Integer(pageParam)),
				Type:   pkmn.Type(i.String(typeParam)),
			})

			switch {
			case errors.Is(err, app.ErrSetNotFound):
				return api.Response{Content: "Set not found. Select one of the available sets."}, nil
			case errors.Is(err, app.ErrPokemonCardNotFound):
				return api.Response{Content: "Card not found with these filters. Omit `name` to list the available cards."}, nil
			case errors.Is(err, app.ErrPokemonCardPageNotFound):
				return api.Response{Content: "Page not found. Use `page:1` to see the available pages."}, nil
			case err != nil:
				return api.Response{}, err
			}

			if result.Total == 0 {
				return api.Response{Content: fmt.Sprintf("No Pokémon cards found for these filters in **%s**.", result.Set)}, nil
			}

			parameters := []string{fmt.Sprintf("Set `%s`", result.Set)}

			if name := i.String(nameParam); name != "" {
				parameters = append(parameters, fmt.Sprintf("Name `%s`", name))
			}

			if rarity := i.String(rarityParam); rarity != "" {
				parameters = append(parameters, fmt.Sprintf("Rarity `%s`", rarity))
			}

			if kind := i.String(typeParam); kind != "" {
				parameters = append(parameters, fmt.Sprintf("Type `%s`", kind))
			}

			if result.Detailed {
				card := result.Cards[0]

				return api.Response{
					Content:   fmt.Sprintf("🔎 **Search results**\n\n**Parameters:** %s\n\n**Cards (1)**\n%s", strings.Join(parameters, " • "), card.Render()),
					ImageURLs: []string{card.PokemonAttr.SpriteURL},
				}, nil
			}

			return api.Response{
				Content: template.SearchCards(strings.Join(parameters, " • "), result.Cards, result.Total, result.Page, result.Pages, 25),
			}, nil
		},
	}
}

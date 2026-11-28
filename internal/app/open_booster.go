package app

import (
	"context"
	"errors"
	"strconv"

	"github.com/charmingruby/alomobot/internal/core/booster"
	"github.com/charmingruby/alomobot/internal/core/booster/set"
)

var ErrSetNotFound = errors.New("set not found")

type OpenBoosterResult struct {
	Set   booster.Set
	Cards []booster.Card
}

func (a *App) OpenBooster(ctx context.Context, name string) (OpenBoosterResult, error) {
	selected, ok := set.FindSet(name)
	if !ok {
		return OpenBoosterResult{}, ErrSetNotFound
	}

	cards, err := selected.Open(ctx)
	if err != nil {
		return OpenBoosterResult{}, err
	}

	for _, card := range cards {
		if card.Type != booster.PokemonCardType {
			continue
		}

		pokemon, err := a.api.GetPokemon(ctx, strconv.Itoa(card.PokemonAttr.ID))
		if err != nil {
			return OpenBoosterResult{}, err
		}

		card.PokemonAttr.Pokemon = pokemon
	}

	return OpenBoosterResult{
		Set:   selected,
		Cards: cards,
	}, nil
}

package app

import (
	"context"
	"errors"
	"strings"

	"github.com/charmingruby/alomobot/internal/core/prize"
	"github.com/charmingruby/alomobot/internal/core/prize/catalog"
)

var ErrInvalidPrizePodium = errors.New("podium players must be nonempty and distinct")

type PodiumPrizeFilter struct {
	Catalog string
	First   string
	Second  string
	Third   string
	Choice  string
}

type PodiumPrizeResult struct {
	Catalog    prize.Catalog
	Placements []prize.Result
}

func (a *App) PodiumPrize(ctx context.Context, filter PodiumPrizeFilter) (PodiumPrizeResult, error) {
	if err := ctx.Err(); err != nil {
		return PodiumPrizeResult{}, err
	}

	if filter.Catalog == "" {
		filter.Catalog = string(catalog.DefaultCatalog)
	}

	selected, ok := catalog.FindCatalog(filter.Catalog)
	if !ok {
		return PodiumPrizeResult{}, ErrPrizeCatalogNotFound
	}

	if filter.First == "" || filter.Second == "" || filter.Third == "" ||
		strings.EqualFold(filter.First, filter.Second) ||
		strings.EqualFold(filter.First, filter.Third) ||
		strings.EqualFold(filter.Second, filter.Third) {
		return PodiumPrizeResult{}, ErrInvalidPrizePodium
	}

	players := []string{filter.First, filter.Second, filter.Third}
	placements := make([]prize.Result, 0, len(players))

	for i, player := range players {
		choice := ""
		if i == 0 {
			choice = filter.Choice
		}

		rewards, err := selected.Roll(ctx, player, prize.Placement(i+1), choice)
		if err != nil {
			return PodiumPrizeResult{}, err
		}

		placements = append(placements, rewards)
	}

	return PodiumPrizeResult{
		Catalog:    selected,
		Placements: placements,
	}, nil
}

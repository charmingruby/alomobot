package app

import (
	"context"

	"github.com/charmingruby/alomobot/internal/core/prize"
	"github.com/charmingruby/alomobot/internal/core/prize/catalog"
)

type RollPrizeFilter struct {
	Catalog   string
	Player    string
	Placement prize.Placement
	Choice    string
}

type RollPrizeResult struct {
	Catalog prize.Catalog
	Result  prize.Result
}

func (a *App) RollPrize(ctx context.Context, filter RollPrizeFilter) (RollPrizeResult, error) {
	if err := ctx.Err(); err != nil {
		return RollPrizeResult{}, err
	}

	if filter.Catalog == "" {
		filter.Catalog = string(catalog.DefaultCatalog)
	}

	selected, ok := catalog.FindCatalog(filter.Catalog)
	if !ok {
		return RollPrizeResult{}, ErrPrizeCatalogNotFound
	}

	result, err := selected.Roll(ctx, filter.Player, filter.Placement, filter.Choice)
	if err != nil {
		return RollPrizeResult{}, err
	}

	return RollPrizeResult{
		Catalog: selected,
		Result:  result,
	}, nil
}

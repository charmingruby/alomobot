package app

import (
	"context"
	"errors"

	"github.com/charmingruby/alomobot/internal/core/prize"
	"github.com/charmingruby/alomobot/internal/core/prize/catalog"
)

var ErrPrizeCatalogNotFound = errors.New("prize catalog not found")

func (a *App) PrizeCatalog(ctx context.Context, id string) (prize.Catalog, error) {
	if err := ctx.Err(); err != nil {
		return prize.Catalog{}, err
	}

	if id == "" {
		id = string(catalog.DefaultCatalog)
	}

	selected, ok := catalog.FindCatalog(id)
	if !ok {
		return prize.Catalog{}, ErrPrizeCatalogNotFound
	}

	return selected, nil
}

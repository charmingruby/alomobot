package catalog

import "github.com/charmingruby/alomobot/internal/core/prize"

const DefaultCatalog = StarterPrize

var Catalogs = map[prize.CatalogID]prize.Catalog{
	StarterPrize: starterPrize,
}

func FindCatalog(id string) (prize.Catalog, bool) {
	selected, ok := Catalogs[prize.CatalogID(id)]

	return selected, ok
}

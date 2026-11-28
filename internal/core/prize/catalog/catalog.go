package catalog

import "github.com/charmingruby/alomobot/internal/core/prize"

var Catalogs = map[prize.CatalogID]prize.Catalog{
	DojoPrize: dojoPrize,
}

func FindCatalog(id string) (prize.Catalog, bool) {
	selected, ok := Catalogs[prize.CatalogID(id)]

	return selected, ok
}

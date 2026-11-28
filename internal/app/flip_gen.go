package app

import (
	"context"
	"math/rand/v2"

	"github.com/charmingruby/alomobot/internal/core/pkmn"
)

func (a *App) FlipGen(_ context.Context) pkmn.Gen {
	return pkmn.Gens[rand.IntN(len(pkmn.Gens))]
}

package app

import (
	"context"
	"math/rand/v2"

	"github.com/charmingruby/alomobot/internal/core/pkmn"
)

func (a *App) FlipType(_ context.Context) pkmn.Type {
	return pkmn.Types[rand.IntN(len(pkmn.Types))]
}

package app

import (
	"context"
	"errors"
	"strconv"

	"github.com/charmingruby/alomobot/internal/core/pkmn"
)

const (
	partySize    = 6
	MaxBenchSize = 18
)

var ErrInvalidBenchSize = errors.New("bench size must be between 0 and 18")

type FlipPartyFilter struct {
	Bench int
}

func (a *App) FlipParty(ctx context.Context, filter FlipPartyFilter) ([]pkmn.Pokemon, []pkmn.Pokemon, error) {
	if filter.Bench < 0 || filter.Bench > MaxBenchSize {
		return nil, nil, ErrInvalidBenchSize
	}

	party := make([]pkmn.Pokemon, 0, partySize)
	bench := make([]pkmn.Pokemon, 0, filter.Bench)
	unique := make(map[int]bool, partySize+filter.Bench)

	for len(party) < partySize || len(bench) < filter.Bench {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}

		id := pkmn.RandomNationalDexID()
		if unique[id] {
			continue
		}

		p, err := a.api.GetPokemon(ctx, strconv.Itoa(id))
		if err != nil {
			return nil, nil, err
		}

		if len(party) < partySize {
			party = append(party, p)
		} else {
			bench = append(bench, p)
		}

		unique[id] = true
	}

	return party, bench, nil
}

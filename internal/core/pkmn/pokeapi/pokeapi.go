package pokeapi

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/charmingruby/alomobot/internal/core/pkmn"
	"github.com/charmingruby/alomobot/internal/core/pkmn/pokeapi/data"
)

const baseURL = "https://pokeapi.co/api/v2"

var ErrPokemonNotFound = errors.New("pokemon not found")

type PokeAPI struct {
	client *http.Client
}

func New() *PokeAPI {
	return &PokeAPI{
		client: &http.Client{Timeout: 5 * time.Second},
	}
}

// GetPokemon looks up a Pokémon by its PokéAPI name or numeric ID.
func (p *PokeAPI) GetPokemon(ctx context.Context, identifier string) (pkmn.Pokemon, error) {
	endpoint := baseURL + "/pokemon/" + url.PathEscape(strings.ToLower(strings.TrimSpace(identifier)))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return pkmn.Pokemon{}, fmt.Errorf("create pokemon request: %w", err)
	}

	res, err := p.client.Do(req)
	if err != nil {
		return pkmn.Pokemon{}, fmt.Errorf("get pokemon: %w", err)
	}

	defer res.Body.Close()

	if res.StatusCode == http.StatusNotFound {
		return pkmn.Pokemon{}, fmt.Errorf("%w: %s", ErrPokemonNotFound, identifier)
	}

	if res.StatusCode != http.StatusOK {
		return pkmn.Pokemon{}, fmt.Errorf("get pokemon: unexpected status %d", res.StatusCode)
	}

	var poke data.Pokemon
	if err := json.UnmarshalRead(res.Body, &poke); err != nil {
		return pkmn.Pokemon{}, fmt.Errorf("decode pokemon: %w", err)
	}

	var primaryType pkmn.Type
	var secondaryType *pkmn.Type

	for _, t := range poke.Types {
		if t.Slot == 1 {
			primaryType = pkmn.Type(t.Type.Name)
			continue
		}

		secondaryType = new(pkmn.Type(t.Type.Name))
	}

	return pkmn.Pokemon{
		ID:            poke.ID,
		Name:          poke.Name,
		PrimaryType:   primaryType,
		SecondaryType: secondaryType,
		SpriteURL:     poke.Sprites.Other.OfficialArtwork.FrontDefault,
	}, nil
}

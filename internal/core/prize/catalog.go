package prize

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
)

var ErrInvalidPrize = errors.New("invalid prize request")

type CatalogID string

type PoolID string

const (
	MainPool      PoolID = "main"
	BasePool      PoolID = "base"
	ShinyPool     PoolID = "shinies"
	ItemsPool     PoolID = "items"
	LegendaryPool PoolID = "legendaries"
)

type PodiumRule struct {
	Spins             int
	GuaranteedRewards []RewardID
}

type Catalog struct {
	ID             CatalogID
	Name           string
	Pools          map[PoolID][]string
	ItemQuantities map[string]int
	Rewards        []Reward
	PodiumRules    map[Placement]PodiumRule
}

func (c Catalog) String() string {
	return c.Name
}

// Roll resolves one placement's full reward allocation. Calling it again draws
// again; there are no balances, event records or previously claimed rewards.
func (c Catalog) Roll(ctx context.Context, player string, placement Placement, choice string) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}

	rule, ok := c.PodiumRules[placement]
	if !ok {
		return Result{}, fmt.Errorf("%w: placement must be 1st, 2nd or 3rd", ErrInvalidPrize)
	}

	result := Result{
		Player:    player,
		Placement: placement,
	}

	choiceHandled := choice == ""

	for _, id := range rule.GuaranteedRewards {
		index := slices.IndexFunc(c.Rewards, func(reward Reward) bool {
			return reward.ID == id
		})

		reward := c.Rewards[index]

		if reward.Selection == SelectionChoice {
			choiceHandled = true

			if choice == "" {
				result.Choices = append(result.Choices, ChoiceOptions{
					Name:    reward.Name,
					Entries: c.Pools[reward.Pool],
				})

				continue
			}
		}

		award, err := c.resolve(reward, choice)
		if err != nil {
			return Result{}, err
		}

		result.Guaranteed = append(result.Guaranteed, award)
	}

	if !choiceHandled {
		return Result{}, fmt.Errorf("%w: this placement has no Pokémon choice", ErrInvalidPrize)
	}

	for range rule.Spins {
		if err := ctx.Err(); err != nil {
			return Result{}, err
		}

		ticket := rand.Float64() * 100

		var selected Reward

		for _, r := range c.Rewards {
			if r.Selection != SelectionRandom || r.Chances[placement] <= 0 {
				continue
			}

			ticket -= r.Chances[placement]
			if ticket < 0 {
				selected = r
				break
			}
		}

		if selected.ID == "" {
			return Result{}, fmt.Errorf("%w: no eligible reward for placement %s", ErrInvalidPrize, placement.String())
		}

		a, err := c.resolve(selected, "")
		if err != nil {
			return Result{}, err
		}

		result.Spins = append(result.Spins, a)
	}

	return result, nil
}

func (c Catalog) resolve(r Reward, choice string) (Award, error) {
	entries := c.Pools[r.Pool]

	var entry string

	if r.Selection == SelectionChoice {
		for _, e := range entries {
			if strings.EqualFold(e, choice) {
				entry = e
				break
			}
		}
	} else {
		entry = entries[rand.IntN(len(entries))]
	}

	if entry == "" {
		return Award{}, fmt.Errorf("%w: reward %q has no selectable entry for %q", ErrInvalidPrize, r.ID, choice)
	}

	attributes := r.Attributes

	if r.Type == TypeItem {
		if quantity := c.ItemQuantities[entry]; quantity > 0 {
			attributes.Quantity = quantity
		}
	}

	return Award{
		Type:       r.Type,
		Entry:      entry,
		Attributes: attributes,
	}, nil
}

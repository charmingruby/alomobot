package catalog

import "github.com/charmingruby/alomobot/internal/core/prize"

const DojoPrize prize.CatalogID = "Dojo"

var dojoPrize = prize.Catalog{
	ID:   DojoPrize,
	Name: "Dojo",

	Pools: map[prize.PoolID][]string{
		prize.MainPool: {
			"Lucario",
			"Hawlucha",
			"Infernape",
			"Kommo-o",
			"Blaziken",
		},
		prize.BasePool: {
			"Riolu",
			"Hawlucha",
			"Chimchar",
			"Jangmo-o",
			"Torchic",
		},
		prize.ShinyPool: {
			"Buneary",
			"Tyrogue",
			"Poliwag",
			"Croagunk",
		},
		prize.ItemsPool: {
			"Mega Stone of choice",
			"Gold Bottle Cap",
			"Silver Bottle Cap",
			"Ability Patch",
			"TMs of choice",
			"Money Block Pack",
			"Ability Capsule",
		},
		prize.LegendaryPool: {
			"Marshadow",
		},
	},

	ItemQuantities: map[string]int{
		"Mega Stone of choice": 1,
		"Gold Bottle Cap":      1,
		"Silver Bottle Cap":    3,
		"Ability Patch":        1,
		"TMs of choice":        3,
		"Money Block Pack":     2,
		"Ability Capsule":      1,
	},

	Rewards: []prize.Reward{
		{
			ID:        prize.ShinyLegendaryReward,
			Name:      "Shiny Legendary",
			Type:      prize.TypePokemon,
			Selection: prize.SelectionRandom,
			Pool:      prize.LegendaryPool,
			Attributes: prize.Attributes{
				Shiny: true,
			},
			Chances: prize.Chances{
				prize.FirstPlace: 0.3,
			},
		},
		{
			ID:        prize.LegendaryReward,
			Name:      "Legendary",
			Type:      prize.TypePokemon,
			Selection: prize.SelectionRandom,
			Pool:      prize.LegendaryPool,
			Chances: prize.Chances{
				prize.FirstPlace: 2.2,
			},
		},
		{
			ID:        prize.ShinyCompetitiveReward,
			Name:      "Shiny BR",
			Type:      prize.TypePokemon,
			Selection: prize.SelectionRandom,
			Pool:      prize.MainPool,
			Attributes: prize.Attributes{
				Shiny:       true,
				BattleReady: true,
			},
			Chances: prize.Chances{
				prize.FirstPlace:  7.5,
				prize.SecondPlace: 3,
			},
		},
		{
			ID:        prize.ChampionChoiceReward,
			Name:      "Champion's Shiny BR",
			Type:      prize.TypePokemon,
			Selection: prize.SelectionChoice,
			Pool:      prize.MainPool,
			Attributes: prize.Attributes{
				Shiny:       true,
				BattleReady: true,
			},
		},
		{
			ID:        prize.CompetitiveReward,
			Name:      "BR",
			Type:      prize.TypePokemon,
			Selection: prize.SelectionRandom,
			Pool:      prize.MainPool,
			Attributes: prize.Attributes{
				BattleReady: true,
			},
			Chances: prize.Chances{
				prize.FirstPlace:  14,
				prize.SecondPlace: 10,
				prize.ThirdPlace:  5,
			},
		},
		{
			ID:        prize.ShinyReward,
			Name:      "Shiny",
			Type:      prize.TypePokemon,
			Selection: prize.SelectionRandom,
			Pool:      prize.ShinyPool,
			Attributes: prize.Attributes{
				Shiny: true,
			},
			Chances: prize.Chances{
				prize.FirstPlace:  16,
				prize.SecondPlace: 12,
				prize.ThirdPlace:  10,
			},
		},
		{
			ID:        prize.SixIVsReward,
			Name:      "BP",
			Type:      prize.TypePokemon,
			Selection: prize.SelectionRandom,
			Pool:      prize.BasePool,
			Attributes: prize.Attributes{
				PerfectIVs:     6,
				CorrectAbility: true,
			},
			Chances: prize.Chances{
				prize.FirstPlace:  20,
				prize.SecondPlace: 20,
				prize.ThirdPlace:  20,
			},
		},
		{
			ID:        prize.PromisingReward,
			Name:      "4 Perfect IVs",
			Type:      prize.TypePokemon,
			Selection: prize.SelectionRandom,
			Pool:      prize.BasePool,
			Attributes: prize.Attributes{
				PerfectIVs: 4,
			},
			Chances: prize.Chances{
				prize.FirstPlace:  15,
				prize.SecondPlace: 25,
				prize.ThirdPlace:  35,
			},
		},
		{
			ID:        prize.ItemsReward,
			Name:      "Item",
			Type:      prize.TypeItem,
			Selection: prize.SelectionRandom,
			Pool:      prize.ItemsPool,
			Attributes: prize.Attributes{
				Quantity: 1,
			},
			Chances: prize.Chances{
				prize.FirstPlace:  25,
				prize.SecondPlace: 30,
				prize.ThirdPlace:  30,
			},
		},
	},

	PodiumRules: map[prize.Placement]prize.PodiumRule{
		prize.FirstPlace: {
			Spins:             2,
			GuaranteedRewards: []prize.RewardID{prize.ChampionChoiceReward},
		},
		prize.SecondPlace: {
			Spins: 2,
		},
		prize.ThirdPlace: {
			Spins: 1,
		},
	},
}

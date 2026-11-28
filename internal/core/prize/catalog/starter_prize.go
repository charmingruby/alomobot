package catalog

import "github.com/charmingruby/alomobot/internal/core/prize"

const StarterPrize prize.CatalogID = "Starter"

var starterPrize = prize.Catalog{
	ID:      StarterPrize,
	Version: "1",
	Name:    "Starter",

	Pools: map[prize.PoolID][]string{
		prize.MainPool: {
			"Garchomp",
			"Tyranitar",
			"Dragonite",
			"Rotom-Wash",
			"Scizor",
		},
		prize.ItemsPool: {
			"Ability Patch",
			"Gold Bottle Cap",
			"Master Ball",
		},
		prize.LegendaryPool: {
			"Zapdos",
			"Suicune",
			"Rayquaza",
		},
	},

	Rewards: []prize.RewardDefinition{
		{
			ID:                 prize.ItemsReward,
			Name:               "Item",
			Type:               prize.TypeItem,
			Selection:          prize.SelectionRandom,
			Pool:               prize.ItemsPool,
			EligiblePlacements: []prize.Placement{prize.FirstPlace, prize.SecondPlace, prize.ThirdPlace},
			Attributes: prize.Attributes{
				Quantity: 1,
			},
			Chances: prize.Chances{
				prize.FirstPlace:  30,
				prize.SecondPlace: 30,
				prize.ThirdPlace:  30,
			},
		},
		{
			ID:                 prize.PromisingReward,
			Name:               "3 Perfect IVs + Correct Nature",
			Type:               prize.TypePokemon,
			Selection:          prize.SelectionRandom,
			Pool:               prize.MainPool,
			EligiblePlacements: []prize.Placement{prize.FirstPlace, prize.SecondPlace, prize.ThirdPlace},
			Attributes: prize.Attributes{
				PerfectIVs:    3,
				CorrectNature: true,
			},
			Chances: prize.Chances{
				prize.FirstPlace:  15,
				prize.SecondPlace: 25,
				prize.ThirdPlace:  35,
			},
		},
		{
			ID:                 prize.SixIVsReward,
			Name:               "6 Perfect IVs + Correct Ability",
			Type:               prize.TypePokemon,
			Selection:          prize.SelectionRandom,
			Pool:               prize.MainPool,
			EligiblePlacements: []prize.Placement{prize.FirstPlace, prize.SecondPlace, prize.ThirdPlace},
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
			ID:                 prize.ShinyReward,
			Name:               "Shiny",
			Type:               prize.TypePokemon,
			Selection:          prize.SelectionRandom,
			Pool:               prize.MainPool,
			EligiblePlacements: []prize.Placement{prize.FirstPlace, prize.SecondPlace, prize.ThirdPlace},
			Attributes: prize.Attributes{
				Shiny: true,
			},
			Chances: prize.Chances{
				prize.FirstPlace:  15,
				prize.SecondPlace: 12,
				prize.ThirdPlace:  10,
			},
		},
		{
			ID:                 prize.CompetitiveReward,
			Name:               "Battle Ready",
			Type:               prize.TypePokemon,
			Selection:          prize.SelectionRandom,
			Pool:               prize.MainPool,
			EligiblePlacements: []prize.Placement{prize.FirstPlace, prize.SecondPlace, prize.ThirdPlace},
			Attributes: prize.Attributes{
				BattleReady: true,
			},
			Chances: prize.Chances{
				prize.FirstPlace:  12,
				prize.SecondPlace: 10,
				prize.ThirdPlace:  5,
			},
		},
		{
			ID:                 prize.ShinyCompetitiveReward,
			Name:               "Shiny Battle Ready",
			Type:               prize.TypePokemon,
			Selection:          prize.SelectionRandom,
			Pool:               prize.MainPool,
			EligiblePlacements: []prize.Placement{prize.FirstPlace, prize.SecondPlace},
			Attributes: prize.Attributes{
				Shiny:       true,
				BattleReady: true,
			},
			Chances: prize.Chances{
				prize.FirstPlace:  6,
				prize.SecondPlace: 3,
			},
		},
		{
			ID:                 prize.LegendaryReward,
			Name:               "Legendary",
			Type:               prize.TypePokemon,
			Selection:          prize.SelectionRandom,
			Pool:               prize.LegendaryPool,
			EligiblePlacements: []prize.Placement{prize.FirstPlace},
			Chances: prize.Chances{
				prize.FirstPlace: 1.8,
			},
		},
		{
			ID:                 prize.ShinyLegendaryReward,
			Name:               "Shiny Legendary",
			Type:               prize.TypePokemon,
			Selection:          prize.SelectionRandom,
			Pool:               prize.LegendaryPool,
			EligiblePlacements: []prize.Placement{prize.FirstPlace},
			Attributes: prize.Attributes{
				Shiny: true,
			},
			Chances: prize.Chances{
				prize.FirstPlace: 0.2,
			},
		},
		{
			ID:                 prize.ChampionChoiceReward,
			Name:               "Champion's Shiny Battle Ready",
			Type:               prize.TypePokemon,
			Selection:          prize.SelectionChoice,
			Pool:               prize.MainPool,
			EligiblePlacements: []prize.Placement{prize.FirstPlace},
			Attributes: prize.Attributes{
				Shiny:       true,
				BattleReady: true,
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

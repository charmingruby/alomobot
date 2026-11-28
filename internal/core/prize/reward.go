package prize

import (
	"fmt"
	"strings"
)

type RewardType string

const (
	TypeItem    RewardType = "item"
	TypePokemon RewardType = "pokemon"
)

type SelectionMode string

const (
	SelectionRandom SelectionMode = "random"
	SelectionChoice SelectionMode = "choice"
)

type RewardID string

const (
	ItemsReward            RewardID = "items"
	PromisingReward        RewardID = "promising"
	SixIVsReward           RewardID = "six-ivs"
	ShinyReward            RewardID = "shiny"
	CompetitiveReward      RewardID = "competitive"
	ShinyCompetitiveReward RewardID = "shiny-competitive"
	LegendaryReward        RewardID = "legendary"
	ShinyLegendaryReward   RewardID = "shiny-legendary"
	ChampionChoiceReward   RewardID = "champion-choice"
)

type Chances map[Placement]float64

// Attributes describes preparation guarantees, not a complete Pokémon build.
type Attributes struct {
	Shiny          bool
	PerfectIVs     int
	CorrectNature  bool
	CorrectAbility bool
	EVsTrained     bool
	BattleReady    bool
	Quantity       int
}

func (a Attributes) Render() string {
	var parts []string

	if a.Shiny {
		parts = append(parts, "✨ Shiny")
	}

	if a.BattleReady {
		parts = append(parts, "BR")

		return strings.Join(parts, " • ")
	}

	battlePerfect := a.PerfectIVs == 6 && a.CorrectAbility
	if battlePerfect {
		parts = append(parts, "BP")
	} else if a.PerfectIVs > 0 {
		parts = append(parts, fmt.Sprintf("%d Perfect IVs", a.PerfectIVs))
	}

	if a.CorrectNature {
		parts = append(parts, "Correct Nature")
	}

	if a.CorrectAbility && !battlePerfect {
		parts = append(parts, "Correct Ability")
	}

	if a.EVsTrained {
		parts = append(parts, "Trained EVs")
	}

	return strings.Join(parts, " • ")
}

type RewardDefinition struct {
	ID                 RewardID
	Name               string
	Type               RewardType
	Selection          SelectionMode
	Pool               PoolID
	EligiblePlacements []Placement
	Attributes         Attributes
	Chances            Chances
}

type Award struct {
	Type       RewardType
	Entry      string
	Attributes Attributes
}

func (a Award) Render() string {
	if a.Type == TypeItem {
		return fmt.Sprintf("**%dx %s**", a.Attributes.Quantity, a.Entry)
	}

	attributes := a.Attributes.Render()
	if attributes == "" {
		return fmt.Sprintf("**%s**", a.Entry)
	}

	return fmt.Sprintf("**%s** • %s", a.Entry, attributes)
}

package booster

import (
	"errors"
	"testing"

	"github.com/charmingruby/alomobot/internal/core/pkmn"
)

func TestDrawFilterValidate(t *testing.T) {
	valid := []DrawFilter{
		{Quantity: 1},
		{Quantity: MaxDrawQuantity},
		{Quantity: 1, MinRarity: RareRarity},
		{Quantity: 1, MaxRarity: RareRarity},
		{Quantity: 1, MinRarity: RareRarity, MaxRarity: RareRarity},
		{Quantity: 1, Types: []pkmn.Type{pkmn.TypeWater, pkmn.TypeBug}},
	}

	for _, filter := range valid {
		if err := filter.Validate(); err != nil {
			t.Errorf("valid filter %+v: %v", filter, err)
		}
	}

	invalid := []DrawFilter{
		{Quantity: -1},
		{Quantity: 0},
		{Quantity: MaxDrawQuantity + 1},
		{Quantity: 1, MinRarity: "unknown"},
		{Quantity: 1, MaxRarity: "unknown"},
		{Quantity: 1, MinRarity: RareRarity, MaxRarity: CommonRarity},
		{Quantity: 1, Types: []pkmn.Type{"unknown"}},
	}

	for _, filter := range invalid {
		if err := filter.Validate(); !errors.Is(err, ErrInvalidDrawFilter) {
			t.Errorf("invalid filter %+v: got %v", filter, err)
		}
	}
}

func TestDrawFilterNormalize(t *testing.T) {
	filter := (DrawFilter{}).Normalize()
	if filter.Quantity != 1 {
		t.Fatalf("default quantity: got %d, want 1", filter.Quantity)
	}

	if err := filter.Validate(); err != nil {
		t.Fatal(err)
	}
}

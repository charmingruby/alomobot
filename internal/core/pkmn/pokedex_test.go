package pkmn

import "testing"

func TestRandomNationalDexID(t *testing.T) {
	for range 100_000 {
		id := RandomNationalDexID()
		if id < 1 || id > NationalDexCount {
			t.Fatalf("ID %d is outside 1–%d", id, NationalDexCount)
		}
	}
}

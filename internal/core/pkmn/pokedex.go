package pkmn

import "math/rand/v2"

const NationalDexCount = 1025

func RandomNationalDexID() int {
	return rand.IntN(NationalDexCount) + 1
}

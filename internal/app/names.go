package app

import "math/rand/v2"

var tamagotchiNames = []string{
	"Leslie",
	"Ron",
	"Ann",
	"April",
	"Andy",
	"Ben",
	"Tom",
	"Donna",
	"Jerry",
	"Chris",
	"Craig",
	"Jean-Ralphio",
	"Mona-Lisa",
	"Perd",
	"Jeremy",
	"Bobby",
	"Tammy One",
	"Tammy Two",
	"Shauna Malwae-Tweep",
	"Joan",
}

func randomName() string {
	if len(tamagotchiNames) == 0 {
		return "Olaf"
	}
	return tamagotchiNames[rand.IntN(len(tamagotchiNames))]
}

package app

import (
	"strings"
	"time"

	"github.com/ezeoleaf/termagotchi/internal/game"
)

// Sprite templates use E for the eyes and M for the mouth.
const (
	eggSprite = `
   ___
  /   \
 | o . |
 |  .  |
  \___/`

	crackedEggSprite = `
   ___
  / / \
 | o\. |
 |  .\ |
  \___/`

	babySprite = `
   ___
  /   \
 ( E E )
  \ M /
   ^-^`

	childSprite = `
  /\_/\
 ( E E )
 /  M  \
 \__~__/`

	teenSprite = `
   /\_/\
  ( E E )
  /| M |\
 /_|___|_\
    | |`

	classicSprite = `
   /\___/\
  ( E   E )
  /|  M  |\
 /_| ___ |_\
    /   \
   _\   /_`

	angelSprite = `
    o~~~o
   /\___/\
 }( E   E ){
  /|  M  |\
 /_| ___ |_\
    /   \
   _\   /_`

	chonkSprite = `
   /\_____/\
  (  E   E  )
 (     M     )
(             )
 (___     ___)
     ""   ""`

	gremlinSprite = `
 /\  ___  /\
/  \/   \/  \
\  ( E E )  /
 \_/  M  \_/
   | /W\ |
   /_/ \_\`

	graveSprite = `
   _____
  /     \
 |  RIP  |
 |       |
 |       |
~~~~~~~~~~~`
)

var faces = map[game.Mood]struct{ eyes, mouth string }{
	game.MoodHappy:    {"^", "v"},
	game.MoodNeutral:  {"o", "-"},
	game.MoodSad:      {";", "n"},
	game.MoodSick:     {"@", "~"},
	game.MoodSleeping: {"-", "."},
}

func spriteTemplate(p *game.Pet, now time.Time) string {
	if !p.IsAlive {
		return graveSprite
	}
	switch p.Stage {
	case game.StageEgg:
		if _, hatchAt, ok := p.NextStage(); ok && hatchAt.Sub(now) < 3*time.Minute {
			return crackedEggSprite
		}
		return eggSprite
	case game.StageBaby:
		return babySprite
	case game.StageChild:
		return childSprite
	case game.StageTeen:
		return teenSprite
	}
	switch p.Form {
	case game.FormAngel:
		return angelSprite
	case game.FormChonk:
		return chonkSprite
	case game.FormGremlin:
		return gremlinSprite
	default:
		return classicSprite
	}
}

// renderSprite draws the pet for an animation frame. Every line of the art is
// padded to the same width so that center alignment keeps its shape.
func renderSprite(p *game.Pet, now time.Time, frame int) string {
	mood := p.Mood()
	face := faces[mood]
	if mood != game.MoodSleeping && mood != game.MoodDead && frame%5 == 4 {
		face.eyes = "-" // blink
	}

	art := strings.ReplaceAll(spriteTemplate(p, now), "E", face.eyes)
	art = strings.ReplaceAll(art, "M", face.mouth)
	lines := strings.Split(strings.Trim(art, "\n"), "\n")

	width := 0
	for _, l := range lines {
		width = max(width, len(l))
	}

	// Eggs wobble by shifting one column; happy pets bounce.
	left, right := 0, 0
	if p.IsAlive && p.Stage == game.StageEgg {
		left = frame % 2
		right = 1 - left
	}
	bounce := mood == game.MoodHappy && p.Stage != game.StageEgg && frame%2 == 1

	var out []string
	switch {
	case mood == game.MoodSleeping:
		zs := []string{"z", "z Z", "z Z z"}[frame%3]
		out = append(out, strings.Repeat(" ", width+left+right-len(zs))+zs)
	case !bounce:
		out = append(out, strings.Repeat(" ", width+left+right))
	}
	for _, l := range lines {
		out = append(out, strings.Repeat(" ", left)+l+strings.Repeat(" ", width-len(l)+right))
	}
	if bounce {
		out = append(out, strings.Repeat(" ", width+left+right))
	}

	if p.IsAlive && p.Poop > 0 {
		out = append(out, "", strings.TrimSpace(strings.Repeat("💩 ", p.Poop)))
	}
	return strings.Join(out, "\n")
}

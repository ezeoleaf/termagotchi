package game

import (
	"fmt"
	"strings"
)

func (p *Pet) Icon() string {
	if !p.IsAlive {
		return "🪦"
	}
	switch p.Stage {
	case StageEgg:
		return "🥚"
	case StageBaby:
		return "🐣"
	case StageChild:
		return "🐥"
	case StageTeen:
		return "🐤"
	}
	switch p.Form {
	case FormAngel:
		return "😇"
	case FormChonk:
		return "🐷"
	case FormGremlin:
		return "👹"
	default:
		return "🐔"
	}
}

// Title is e.g. "Leslie the child" or "Leslie the gremlin adult".
func (p *Pet) Title() string {
	if p.Stage == StageAdult && p.Form != FormNone {
		return fmt.Sprintf("%s the %s %s", p.Name, p.Form, p.Stage)
	}
	return fmt.Sprintf("%s the %s", p.Name, p.Stage)
}

// StatusLine is a one-line summary for `termagotchi status`.
func (p *Pet) StatusLine() string {
	if !p.IsAlive {
		return fmt.Sprintf("%s %s has passed away (%s).", p.Icon(), p.Name, p.CauseOfDeath)
	}
	parts := []string{p.Icon() + " " + p.Title()}
	if p.Stage != StageEgg {
		parts = append(parts, fmt.Sprintf("fullness %.0f · happiness %.0f · health %.0f · energy %.0f",
			p.Fullness(), p.Happiness, p.Health, p.Energy))
	}
	if p.Poop > 0 {
		parts = append(parts, strings.Repeat("💩", p.Poop))
	}
	if p.Sick {
		parts = append(parts, "sick")
	}
	if p.Asleep {
		parts = append(parts, "asleep")
	}
	return strings.Join(parts, " · ")
}

// ShortStatus is a compact summary meant for shell prompts and status bars.
func (p *Pet) ShortStatus() string {
	needs := p.Needs()
	switch {
	case !p.IsAlive:
		return p.Icon() + " " + p.Name
	case len(needs) > 0:
		return fmt.Sprintf("%s %s %s!", p.Icon(), p.Name, needs[0].Text)
	case p.Asleep:
		return fmt.Sprintf("%s %s 💤", p.Icon(), p.Name)
	default:
		return fmt.Sprintf("%s %s", p.Icon(), p.Name)
	}
}

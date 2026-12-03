package game

import (
	"fmt"
	"math"
	"strings"
	"time"
)

type EventType string

const (
	EventNew       EventType = "NEW"
	EventHatch     EventType = "HATCH"
	EventEvolution EventType = "EVOLUTION"
	EventFeed      EventType = "FEED"
	EventPlay      EventType = "PLAY"
	EventSleep     EventType = "SLEEP"
	EventWake      EventType = "WAKE"
	EventClean     EventType = "CLEAN"
	EventMedicine  EventType = "MEDICINE"
	EventPoop      EventType = "POOP"
	EventSick      EventType = "SICK"
	EventCollapse  EventType = "COLLAPSE"
	EventWarning   EventType = "WARNING"
	EventDeath     EventType = "DEATH"
	EventRestart   EventType = "RESTART"
	EventProgress  EventType = "PROGRESS"
)

type Event struct {
	Type    EventType `yaml:"type"`
	Message string    `yaml:"message"`
	Time    time.Time `yaml:"time"`
}

func NewEvent(t time.Time, typ EventType, format string, args ...any) Event {
	return Event{Type: typ, Message: fmt.Sprintf(format, args...), Time: t}
}

const (
	// Step is the simulation resolution.
	Step = 10 * time.Second
	// OfflineRate slows decay while the game is closed, so a pet survives
	// a night or a weekend away but not a long neglect.
	OfflineRate = 0.2
	// MaxCatchUp bounds how much closed time is simulated on startup.
	MaxCatchUp = 7 * 24 * time.Hour

	collapseNap   = 2 * time.Hour
	sickRiskLimit = 20.0
	wastePerPoop  = 40.0
)

// Per simulated hour.
const (
	hungerAwake        = 12.0
	hungerAsleep       = 6.0
	boredomAwake       = 4.0
	hungryUnhappiness  = 6.0
	poopUnhappiness    = 3.0
	grumpyUnhappiness  = 6.0
	sickUnhappiness    = 3.0
	energyDrainAwake   = 8.0
	energyDrainExtra   = 4.0 // when overweight or sick
	energyGainAsleep   = 40.0
	starvationDamage   = 6.0
	lonelinessDamage   = 3.0
	illnessDamage      = 4.0
	underweightDamage  = 2.0
	healAwake          = 2.0
	healAsleep         = 4.0
	hungryWeightLoss   = 1.0
	digestionRate      = 20.0
	sickRiskPerPoop    = 4.0
	sickRiskWeight     = 2.0
	sickRiskStarving   = 4.0
	sickRiskRecovering = 2.0
)

// Advance simulates the pet from LastUpdate up to now. rate scales simulated
// time: 1 while playing, OfflineRate when catching up after the game was closed.
func (p *Pet) Advance(now time.Time, rate float64) []Event {
	if p.LastUpdate.IsZero() || p.LastUpdate.After(now) {
		p.LastUpdate = now
		return nil
	}
	if now.Sub(p.LastUpdate) > MaxCatchUp {
		p.LastUpdate = now.Add(-MaxCatchUp)
	}

	var events []Event
	for !p.LastUpdate.Add(Step).After(now) {
		p.LastUpdate = p.LastUpdate.Add(Step)
		events = append(events, p.step(p.LastUpdate, Step.Hours()*rate)...)
	}
	return events
}

// CatchUp applies the time that passed while the game was closed and adds a
// summary event when it was long enough to matter.
func (p *Pet) CatchUp(now time.Time) []Event {
	before := *p
	away := now.Sub(p.LastUpdate)
	events := p.Advance(now, OfflineRate)
	if away < time.Minute || !before.IsAlive || (before.Stage == StageEgg && p.Stage == StageEgg) {
		return events
	}

	var changes []string
	for _, c := range []struct {
		name          string
		before, after float64
	}{
		{"fullness", before.Fullness(), p.Fullness()},
		{"happiness", before.Happiness, p.Happiness},
		{"health", before.Health, p.Health},
		{"energy", before.Energy, p.Energy},
	} {
		if d := math.Round(c.after - c.before); d != 0 {
			changes = append(changes, fmt.Sprintf("%s %+.0f", c.name, d))
		}
	}
	summary := "nothing changed"
	if len(changes) > 0 {
		summary = strings.Join(changes, ", ")
	}
	return append(events, NewEvent(now, EventProgress, "While you were away for %s: %s.", FormatDuration(away), summary))
}

func (p *Pet) step(t time.Time, h float64) []Event {
	if !p.IsAlive {
		return nil
	}

	events := p.grow(t)
	if p.Stage == StageEgg {
		return events
	}

	if p.Asleep && !t.Before(p.SleepUntil) {
		p.Asleep = false
		events = append(events, NewEvent(t, EventWake, "%s woke up.", p.Name))
	}

	prev := *p

	if p.Asleep {
		p.Hunger = clamp(p.Hunger + hungerAsleep*h)
	} else {
		p.Hunger = clamp(p.Hunger + hungerAwake*h)
	}

	happy := -poopUnhappiness * float64(p.Poop)
	if !p.Asleep {
		happy -= boredomAwake
		if p.Energy <= 5 {
			happy -= grumpyUnhappiness
		}
	}
	if p.Hunger >= 75 {
		happy -= hungryUnhappiness
	}
	if p.Sick {
		happy -= sickUnhappiness
	}
	p.Happiness = clamp(p.Happiness + happy*h)

	if p.Asleep {
		p.Energy = clamp(p.Energy + energyGainAsleep*h)
	} else {
		drain := energyDrainAwake
		if p.Overweight() {
			drain += energyDrainExtra
		}
		if p.Sick {
			drain += energyDrainExtra
		}
		p.Energy = clamp(p.Energy - drain*h)
	}

	if p.Hunger >= 70 {
		p.Weight = max(minWeight, p.Weight-hungryWeightLoss*h)
	}

	damage, worst, cause := 0.0, 0.0, ""
	hurt := func(amount float64, reason string) {
		damage += amount
		if amount > worst { // the biggest contributor names the cause
			worst, cause = amount, reason
		}
	}
	if p.Hunger >= 90 {
		hurt(starvationDamage, "starvation")
	}
	if p.Sick {
		hurt(illnessDamage, "illness")
	}
	if p.Happiness <= 10 {
		hurt(lonelinessDamage, "loneliness")
	}
	if p.Underweight() {
		hurt(underweightDamage, "malnutrition")
	}
	switch {
	case damage > 0:
		p.Health = clamp(p.Health - damage*h)
	case p.Hunger < 60 && p.Happiness >= 40:
		heal := healAwake
		if p.Asleep {
			heal = healAsleep
		}
		p.Health = clamp(p.Health + heal*h)
	}

	events = append(events, p.digest(t, h)...)
	events = append(events, p.catchSickness(t, h)...)

	if !p.Asleep && p.Energy <= 0 {
		p.Asleep = true
		p.SleepUntil = t.Add(collapseNap)
		p.LastSleep = t
		p.CareMistakes++
		events = append(events, NewEvent(t, EventCollapse, "%s collapsed from exhaustion and fell asleep.", p.Name))
	}

	if prev.Hunger < 75 && p.Hunger >= 75 {
		events = append(events, NewEvent(t, EventWarning, "%s is getting hungry.", p.Name))
	}
	if prev.Hunger < 100 && p.Hunger >= 100 {
		p.CareMistakes++
	}
	if prev.Happiness > 0 && p.Happiness <= 0 {
		p.CareMistakes++
	}
	if !p.Asleep && prev.Energy >= 20 && p.Energy < 20 {
		events = append(events, NewEvent(t, EventWarning, "%s is getting sleepy.", p.Name))
	}

	if p.Health <= 0 {
		p.IsAlive = false
		p.Asleep = false
		p.DiedAt = t
		p.CauseOfDeath = cause
		events = append(events, NewEvent(t, EventDeath, "%s has passed away (%s)... 💔", p.Name, cause))
	}

	return events
}

func (p *Pet) grow(t time.Time) []Event {
	next := stageFor(t.Sub(p.Created))
	if stageRank(next) <= stageRank(p.Stage) {
		return nil
	}

	prev := p.Stage
	p.Stage = next
	switch {
	case prev == StageEgg:
		return []Event{NewEvent(t, EventHatch, "The egg hatched! Say hi to %s. 🐣", p.Name)}
	case next == StageAdult:
		p.Form = p.decideForm()
		return []Event{NewEvent(t, EventEvolution, "%s grew into a %s adult! 🎉", p.Name, p.Form)}
	default:
		return []Event{NewEvent(t, EventEvolution, "%s evolved into a %s! 🎉", p.Name, next)}
	}
}

func (p *Pet) decideForm() Form {
	switch {
	case p.Overweight():
		return FormChonk
	case p.CareMistakes <= 2:
		return FormAngel
	case p.CareMistakes >= 6:
		return FormGremlin
	default:
		return FormClassic
	}
}

func (p *Pet) digest(t time.Time, h float64) []Event {
	d := min(p.Digest, digestionRate*h)
	p.Digest -= d
	p.Waste += d
	if p.Waste < wastePerPoop-1e-6 || p.Poop >= maxPoop {
		return nil
	}

	p.Waste = max(0, p.Waste-wastePerPoop)
	p.Poop++
	if p.Poop == 3 {
		p.CareMistakes++
	}
	return []Event{NewEvent(t, EventPoop, "%s pooped. 💩", p.Name)}
}

func (p *Pet) catchSickness(t time.Time, h float64) []Event {
	if p.Sick {
		return nil
	}

	risk := 0.0
	if p.Poop >= 2 {
		risk += sickRiskPerPoop * float64(p.Poop-1)
	}
	if p.Overweight() || p.Underweight() {
		risk += sickRiskWeight
	}
	if p.Hunger >= 95 {
		risk += sickRiskStarving
	}
	if risk == 0 {
		p.SickRisk = max(0, p.SickRisk-sickRiskRecovering*h)
		return nil
	}

	p.SickRisk += risk * h
	if p.SickRisk < sickRiskLimit {
		return nil
	}
	p.SickRisk = 0
	p.Sick = true
	p.CareMistakes++
	return []Event{NewEvent(t, EventSick, "%s got sick. 🤒", p.Name)}
}

// FormatDuration renders a duration compactly, e.g. "2d 3h", "4h 10m", "30m".
func FormatDuration(d time.Duration) string {
	units := []struct {
		size time.Duration
		name string
	}{{24 * time.Hour, "d"}, {time.Hour, "h"}, {time.Minute, "m"}, {time.Second, "s"}}

	d = max(0, d.Truncate(time.Second))
	for i, u := range units[:len(units)-1] {
		if d < u.size {
			continue
		}
		s := fmt.Sprintf("%d%s", d/u.size, u.name)
		if rest := (d % u.size) / units[i+1].size; rest > 0 {
			s += fmt.Sprintf(" %d%s", rest, units[i+1].name)
		}
		return s
	}
	return fmt.Sprintf("%ds", d/time.Second)
}

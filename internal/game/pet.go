// Package game holds the pet simulation. It has no UI or I/O dependencies:
// every function takes the current time explicitly so it can be tested.
package game

import (
	"fmt"
	"time"
)

type Stage string

const (
	StageEgg   Stage = "egg"
	StageBaby  Stage = "baby"
	StageChild Stage = "child"
	StageTeen  Stage = "teen"
	StageAdult Stage = "adult"
)

// stageAges lists when each stage begins, measured from the pet's creation.
var stageAges = []struct {
	stage Stage
	from  time.Duration
}{
	{StageEgg, 0},
	{StageBaby, 10 * time.Minute},
	{StageChild, 4 * time.Hour},
	{StageTeen, 24 * time.Hour},
	{StageAdult, 72 * time.Hour},
}

// Form is the adult variant, decided by how the pet was raised.
type Form string

const (
	FormNone    Form = ""
	FormAngel   Form = "angel"
	FormClassic Form = "classic"
	FormChonk   Form = "chonk"
	FormGremlin Form = "gremlin"
)

type Mood string

const (
	MoodHappy    Mood = "happy"
	MoodNeutral  Mood = "neutral"
	MoodSad      Mood = "sad"
	MoodSick     Mood = "sick"
	MoodSleeping Mood = "sleeping"
	MoodDead     Mood = "dead"
)

const (
	MinHealthyWeight = 25.0
	MaxHealthyWeight = 70.0
	minWeight        = 5.0
	maxPoop          = 5
)

// Pet is the full simulation state and is persisted as-is.
type Pet struct {
	Name         string            `yaml:"name"`
	Stage        Stage             `yaml:"stage"`
	Form         Form              `yaml:"form,omitempty"`
	Hunger       float64           `yaml:"hunger"`    // 0 = full, 100 = starving
	Happiness    float64           `yaml:"happiness"` // 0 = miserable, 100 = ecstatic
	Health       float64           `yaml:"health"`    // 0 = dead, 100 = healthy
	Energy       float64           `yaml:"energy"`    // 0 = exhausted, 100 = energetic
	Weight       float64           `yaml:"weight"`    // grams
	Poop         int               `yaml:"poop"`
	Sick         bool              `yaml:"sick"`
	Asleep       bool              `yaml:"asleep"`
	SleepUntil   time.Time         `yaml:"sleep_until,omitempty"`
	CareMistakes int               `yaml:"care_mistakes"`
	Digest       float64           `yaml:"digest"`    // food not yet digested
	Waste        float64           `yaml:"waste"`     // digested food not yet pooped
	SickRisk     float64           `yaml:"sick_risk"` // becomes sick at sickRiskLimit
	Recent       map[string]Recent `yaml:"recent,omitempty"`
	Created      time.Time         `yaml:"created"`
	LastUpdate   time.Time         `yaml:"last_update"`
	LastFed      time.Time         `yaml:"last_fed,omitempty"`
	LastPlay     time.Time         `yaml:"last_play,omitempty"`
	LastSleep    time.Time         `yaml:"last_sleep,omitempty"`
	IsAlive      bool              `yaml:"is_alive"`
	DiedAt       time.Time         `yaml:"died_at,omitempty"`
	CauseOfDeath string            `yaml:"cause_of_death,omitempty"`
}

// Recent tracks how often an activity was repeated, for diminishing returns.
type Recent struct {
	Last   time.Time `yaml:"last"`
	Streak int       `yaml:"streak"`
}

// Memorial is a past pet, kept in the graveyard.
type Memorial struct {
	Name  string    `yaml:"name"`
	Stage Stage     `yaml:"stage"`
	Form  Form      `yaml:"form,omitempty"`
	Born  time.Time `yaml:"born"`
	Died  time.Time `yaml:"died"`
	Cause string    `yaml:"cause"`
}

func NewPet(name string, now time.Time) *Pet {
	return &Pet{
		Name:       name,
		Stage:      StageEgg,
		Hunger:     30,
		Happiness:  60,
		Health:     100,
		Energy:     100,
		Weight:     40,
		Created:    now,
		LastUpdate: now,
		IsAlive:    true,
	}
}

// Age is how long the pet has lived (frozen at death).
func (p *Pet) Age(now time.Time) time.Duration {
	end := now
	if !p.IsAlive && !p.DiedAt.IsZero() {
		end = p.DiedAt
	}
	if end.Before(p.Created) {
		return 0
	}
	return end.Sub(p.Created)
}

// NextStage returns the stage after the current one and when it begins.
func (p *Pet) NextStage() (Stage, time.Time, bool) {
	for i, s := range stageAges {
		if s.stage == p.Stage && i+1 < len(stageAges) {
			next := stageAges[i+1]
			return next.stage, p.Created.Add(next.from), true
		}
	}
	return "", time.Time{}, false
}

func stageFor(age time.Duration) Stage {
	stage := StageEgg
	for _, s := range stageAges {
		if age >= s.from {
			stage = s.stage
		}
	}
	return stage
}

func stageRank(s Stage) int {
	for i, st := range stageAges {
		if st.stage == s {
			return i
		}
	}
	return 0
}

// Fullness is how hunger is shown to the player, so that like every other
// stat, higher is better: 100 = full, 0 = starving.
func (p *Pet) Fullness() float64 { return 100 - p.Hunger }

func (p *Pet) Overweight() bool  { return p.Weight > MaxHealthyWeight }
func (p *Pet) Underweight() bool { return p.Weight < MinHealthyWeight }

func (p *Pet) Mood() Mood {
	switch {
	case !p.IsAlive:
		return MoodDead
	case p.Asleep:
		return MoodSleeping
	case p.Sick:
		return MoodSick
	case p.Happiness < 30 || p.Health < 30 || p.Hunger >= 80 || p.Energy < 15:
		return MoodSad
	case p.Happiness >= 70 && p.Health >= 70 && p.Hunger < 60:
		return MoodHappy
	default:
		return MoodNeutral
	}
}

// Need is something the pet urgently wants, most important first.
type Need struct {
	Action Action
	Text   string
}

type Action string

const (
	ActionFeed     Action = "feed"
	ActionPlay     Action = "play"
	ActionSleep    Action = "sleep"
	ActionClean    Action = "clean"
	ActionMedicine Action = "medicine"
	ActionRestart  Action = "restart"
)

func (p *Pet) Needs() []Need {
	if !p.IsAlive {
		return []Need{{ActionRestart, fmt.Sprintf("%s has passed away", p.Name)}}
	}
	if p.Stage == StageEgg {
		return nil
	}
	var needs []Need
	if p.Sick {
		needs = append(needs, Need{ActionMedicine, "is sick"})
	}
	switch {
	case p.Hunger >= 90:
		needs = append(needs, Need{ActionFeed, "is starving"})
	case p.Hunger >= 75:
		needs = append(needs, Need{ActionFeed, "is hungry"})
	}
	if p.Poop > 0 {
		needs = append(needs, Need{ActionClean, "needs cleaning"})
	}
	if !p.Asleep && p.Energy < 20 {
		needs = append(needs, Need{ActionSleep, "is sleepy"})
	}
	if p.Happiness < 30 {
		needs = append(needs, Need{ActionPlay, "is bored"})
	}
	return needs
}

// Memorialize records the pet for the graveyard. A living pet is "released".
func (p *Pet) Memorialize(now time.Time) Memorial {
	m := Memorial{Name: p.Name, Stage: p.Stage, Form: p.Form, Born: p.Created, Died: p.DiedAt, Cause: p.CauseOfDeath}
	if p.IsAlive {
		m.Died = now
		m.Cause = "released"
	}
	return m
}

func clamp(v float64) float64 {
	return min(100, max(0, v))
}

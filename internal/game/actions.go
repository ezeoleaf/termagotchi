package game

import (
	"errors"
	"fmt"
	"time"
)

// BoredomWindow is how long a repeated food or game stays less exciting.
const BoredomWindow = 30 * time.Minute

type Food struct {
	Name       string
	Icon       string
	Nutrition  float64
	Happiness  float64
	Energy     float64
	WeightGain float64
	Treat      bool // hurts an overweight pet
}

var Foods = []Food{
	{Name: "Apple", Icon: "🍎", Nutrition: 15, Happiness: 5, Energy: 3, WeightGain: 0.5},
	{Name: "Carrot", Icon: "🥕", Nutrition: 18, Happiness: 4, Energy: 3, WeightGain: 0.3},
	{Name: "Salad", Icon: "🥗", Nutrition: 12, Happiness: 3, Energy: 2, WeightGain: 0.2},
	{Name: "Pizza", Icon: "🍕", Nutrition: 35, Happiness: 15, Energy: 5, WeightGain: 2.0},
	{Name: "Burger", Icon: "🍔", Nutrition: 45, Happiness: 15, Energy: 5, WeightGain: 3.0},
	{Name: "Steak", Icon: "🥩", Nutrition: 50, Happiness: 10, Energy: 8, WeightGain: 3.0},
	{Name: "Ice Cream", Icon: "🍦", Nutrition: 8, Happiness: 25, Energy: 2, WeightGain: 1.5, Treat: true},
	{Name: "Chocolate", Icon: "🍫", Nutrition: 10, Happiness: 25, Energy: 4, WeightGain: 1.0, Treat: true},
}

type Game struct {
	Name       string
	Icon       string
	Happiness  float64
	EnergyCost float64
	Health     float64
	WeightLoss float64
}

var Games = []Game{
	{Name: "Play Ball", Icon: "🎾", Happiness: 20, EnergyCost: 10, Health: 2, WeightLoss: 0.5},
	{Name: "Run Around", Icon: "🏃", Happiness: 15, EnergyCost: 20, Health: 4, WeightLoss: 1.0},
	{Name: "Sing Songs", Icon: "🎵", Happiness: 15, EnergyCost: 4, Health: 1, WeightLoss: 0.1},
	{Name: "Draw Pictures", Icon: "🎨", Happiness: 20, EnergyCost: 6, Health: 1, WeightLoss: 0.2},
	{Name: "Solve Puzzle", Icon: "🧩", Happiness: 25, EnergyCost: 12, Health: 2, WeightLoss: 0.3},
	{Name: "Dance Party", Icon: "💃", Happiness: 30, EnergyCost: 25, Health: 4, WeightLoss: 1.5},
	{Name: "Read Books", Icon: "📚", Happiness: 12, EnergyCost: 3, Health: 1, WeightLoss: 0.1},
	{Name: "Hide & Seek", Icon: "🙈", Happiness: 20, EnergyCost: 15, Health: 3, WeightLoss: 0.8},
}

type SleepOption struct {
	Name     string
	Icon     string
	Duration time.Duration
}

var SleepOptions = []SleepOption{
	{Name: "Quick Nap", Icon: "😪", Duration: 30 * time.Minute},
	{Name: "Long Sleep", Icon: "😴", Duration: 2 * time.Hour},
	{Name: "Full Night", Icon: "🌙", Duration: 8 * time.Hour},
}

func FoodKey(f Food) string { return "food:" + f.Name }
func GameKey(g Game) string { return "game:" + g.Name }

// Excitement is the multiplier (1, 1/2, 1/3, ...) the next repeat of an
// activity would get.
func (p *Pet) Excitement(key string, now time.Time) float64 {
	r, ok := p.Recent[key]
	if !ok || now.Sub(r.Last) >= BoredomWindow {
		return 1
	}
	return 1 / float64(r.Streak+2)
}

func (p *Pet) repeat(key string, now time.Time) float64 {
	mult := p.Excitement(key, now)
	if p.Recent == nil {
		p.Recent = make(map[string]Recent)
	}
	for k, r := range p.Recent {
		if now.Sub(r.Last) >= BoredomWindow {
			delete(p.Recent, k)
		}
	}
	r, ok := p.Recent[key]
	if ok {
		r.Streak++
	}
	r.Last = now
	p.Recent[key] = r
	return mult
}

func (p *Pet) checkAwake() error {
	switch {
	case !p.IsAlive:
		return fmt.Errorf("%s has passed away", p.Name)
	case p.Stage == StageEgg:
		return errors.New("the egg hasn't hatched yet")
	case p.Asleep:
		return fmt.Errorf("%s is sleeping", p.Name)
	}
	return nil
}

func (p *Pet) Feed(f Food, now time.Time) (Event, error) {
	if err := p.checkAwake(); err != nil {
		return Event{}, err
	}
	if p.Hunger < 10 {
		return Event{}, fmt.Errorf("%s is too full to eat", p.Name)
	}

	mult := p.repeat(FoodKey(f), now)
	p.Hunger = clamp(p.Hunger - f.Nutrition)
	p.Happiness = clamp(p.Happiness + f.Happiness*mult)
	p.Energy = clamp(p.Energy + f.Energy)
	p.Weight += f.WeightGain
	p.Digest += f.Nutrition
	p.LastFed = now

	msg := fmt.Sprintf("%s ate %s %s.", p.Name, f.Icon, f.Name)
	if mult < 1 {
		msg += " It's getting tired of it."
	}
	if f.Treat && p.Overweight() {
		p.Health = clamp(p.Health - 3)
		msg += " Too many treats aren't healthy!"
	}
	return NewEvent(now, EventFeed, "%s", msg), nil
}

func (p *Pet) Play(g Game, now time.Time) (Event, error) {
	if err := p.checkAwake(); err != nil {
		return Event{}, err
	}
	if p.Energy < g.EnergyCost {
		return Event{}, fmt.Errorf("%s is too tired for %s", p.Name, g.Name)
	}

	mult := p.repeat(GameKey(g), now)
	if p.Sick {
		mult /= 2
	}
	p.Happiness = clamp(p.Happiness + g.Happiness*mult)
	p.Health = clamp(p.Health + g.Health*mult)
	p.Energy = clamp(p.Energy - g.EnergyCost)
	p.Hunger = clamp(p.Hunger + g.EnergyCost*0.2)
	p.Weight = max(minWeight, p.Weight-g.WeightLoss)
	p.LastPlay = now

	msg := fmt.Sprintf("%s played %s %s.", p.Name, g.Icon, g.Name)
	switch {
	case p.Sick:
		msg += " It doesn't feel well enough to enjoy it."
	case mult < 1:
		msg += " It's getting bored of it."
	}
	return NewEvent(now, EventPlay, "%s", msg), nil
}

func (p *Pet) Sleep(s SleepOption, now time.Time) (Event, error) {
	if err := p.checkAwake(); err != nil {
		return Event{}, err
	}
	if p.Energy >= 90 {
		return Event{}, fmt.Errorf("%s isn't tired", p.Name)
	}

	p.Asleep = true
	p.SleepUntil = now.Add(s.Duration)
	p.LastSleep = now
	return NewEvent(now, EventSleep, "%s went to sleep (%s %s). 💤", p.Name, s.Icon, s.Name), nil
}

func (p *Pet) Wake(now time.Time) (Event, error) {
	if !p.IsAlive || !p.Asleep {
		return Event{}, fmt.Errorf("%s isn't sleeping", p.Name)
	}

	p.Asleep = false
	if now.Before(p.SleepUntil) && p.Energy < 80 {
		p.Happiness = clamp(p.Happiness - 10)
		return NewEvent(now, EventWake, "%s was woken up early and is grumpy.", p.Name), nil
	}
	return NewEvent(now, EventWake, "%s woke up.", p.Name), nil
}

func (p *Pet) Clean(now time.Time) (Event, error) {
	if !p.IsAlive {
		return Event{}, fmt.Errorf("%s has passed away", p.Name)
	}
	if p.Poop == 0 {
		return Event{}, errors.New("nothing to clean up")
	}

	n := p.Poop
	p.Poop = 0
	p.Happiness = clamp(p.Happiness + 5)
	return NewEvent(now, EventClean, "Cleaned up %d 💩.", n), nil
}

func (p *Pet) Medicate(now time.Time) (Event, error) {
	if err := p.checkAwake(); err != nil {
		return Event{}, err
	}
	if !p.Sick {
		return Event{}, fmt.Errorf("%s isn't sick", p.Name)
	}

	p.Sick = false
	p.SickRisk = 0
	p.Health = clamp(p.Health + 10)
	p.Happiness = clamp(p.Happiness - 5)
	return NewEvent(now, EventMedicine, "%s took its medicine. Yuck! 💊", p.Name), nil
}

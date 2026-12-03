package game

import (
	"strings"
	"testing"
	"time"
)

var t0 = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

// hatched returns a fresh baby pet whose clock is at t0.
func hatched() *Pet {
	p := NewPet("Testy", t0.Add(-time.Hour))
	p.Stage = StageBaby
	p.LastUpdate = t0
	return p
}

func hasEvent(events []Event, typ EventType) bool {
	for _, e := range events {
		if e.Type == typ {
			return true
		}
	}
	return false
}

func TestNeglectedPetSurvivesHoursWhilePlaying(t *testing.T) {
	p := hatched()
	var died time.Duration
	for h := 1; h <= 48; h++ {
		p.Advance(t0.Add(time.Duration(h)*time.Hour), 1)
		if !p.IsAlive {
			died = time.Duration(h) * time.Hour
			break
		}
	}
	if died == 0 {
		t.Fatal("pet never died after 48h of neglect")
	}
	if died < 12*time.Hour {
		t.Fatalf("pet died after only %s of neglect", died)
	}
}

func TestPetSurvivesAnHourAway(t *testing.T) {
	p := hatched()
	p.CatchUp(t0.Add(time.Hour))
	if !p.IsAlive || p.Health < 100 {
		t.Fatalf("an hour away should be harmless, health=%.1f alive=%v", p.Health, p.IsAlive)
	}
}

func TestPetSurvivesAWeekendAway(t *testing.T) {
	p := hatched()
	p.CatchUp(t0.Add(60 * time.Hour))
	if !p.IsAlive {
		t.Fatalf("pet died over a weekend away (%s)", p.CauseOfDeath)
	}
}

func TestPetDiesAfterAWeekAway(t *testing.T) {
	p := hatched()
	events := p.CatchUp(t0.Add(7 * 24 * time.Hour))
	if p.IsAlive {
		t.Fatal("pet survived a week of neglect")
	}
	if !hasEvent(events, EventDeath) || p.CauseOfDeath == "" {
		t.Fatalf("missing death event or cause: %q", p.CauseOfDeath)
	}
	if hasEvent(events, EventProgress) != true {
		t.Fatal("expected an away summary")
	}
}

func TestCatchUpSummary(t *testing.T) {
	p := hatched()
	events := p.CatchUp(t0.Add(4 * time.Hour))
	if len(events) == 0 || events[len(events)-1].Type != EventProgress {
		t.Fatalf("expected progress summary, got %+v", events)
	}
	if events := p.CatchUp(p.LastUpdate.Add(30 * time.Second)); hasEvent(events, EventProgress) {
		t.Fatal("short absences shouldn't produce a summary")
	}
}

func TestClockGoingBackwards(t *testing.T) {
	p := hatched()
	if events := p.Advance(t0.Add(-time.Hour), 1); events != nil {
		t.Fatalf("unexpected events %+v", events)
	}
	if !p.LastUpdate.Equal(t0.Add(-time.Hour)) {
		t.Fatal("LastUpdate should reset to the earlier time")
	}
}

func TestEggHatches(t *testing.T) {
	p := NewPet("Eggy", t0)
	if _, err := p.Feed(Foods[0], t0); err == nil {
		t.Fatal("eggs shouldn't eat")
	}
	p.Advance(t0.Add(9*time.Minute), 1)
	if p.Stage != StageEgg || p.Hunger != 30 {
		t.Fatalf("egg should be dormant, stage=%s hunger=%.1f", p.Stage, p.Hunger)
	}
	events := p.Advance(t0.Add(11*time.Minute), 1)
	if p.Stage != StageBaby || !hasEvent(events, EventHatch) {
		t.Fatalf("egg should hatch, stage=%s events=%+v", p.Stage, events)
	}
}

func TestFeed(t *testing.T) {
	p := hatched()
	p.Hunger = 60
	ev, err := p.Feed(Foods[0], t0)
	if err != nil || ev.Type != EventFeed {
		t.Fatalf("feed failed: %v", err)
	}
	if p.Hunger != 45 || p.Weight != 40.5 || p.Digest != 15 {
		t.Fatalf("unexpected stats %+v", p)
	}

	p.Hunger = 5
	if _, err := p.Feed(Foods[0], t0); err == nil {
		t.Fatal("full pet should refuse food")
	}
}

func TestRepeatsAreLessExciting(t *testing.T) {
	p := hatched()
	p.Happiness = 0
	ball := Games[0]

	gains := []float64{}
	for i := 0; i < 3; i++ {
		before := p.Happiness
		if _, err := p.Play(ball, t0.Add(time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
		gains = append(gains, p.Happiness-before)
	}
	if gains[0] != 20 || gains[1] != 10 || gains[2] <= 6 || gains[2] >= 7 {
		t.Fatalf("unexpected diminishing returns %v", gains)
	}

	before := p.Happiness
	if _, err := p.Play(ball, t0.Add(BoredomWindow+3*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if p.Happiness-before != 20 {
		t.Fatal("boredom should wear off")
	}
}

func TestPlayNeedsEnergy(t *testing.T) {
	p := hatched()
	p.Energy = 5
	if _, err := p.Play(Games[0], t0); err == nil {
		t.Fatal("tired pet shouldn't play")
	}
}

func TestSleepTakesTime(t *testing.T) {
	p := hatched()
	p.Energy = 30
	if _, err := p.Sleep(SleepOptions[1], t0); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Play(Games[0], t0); err == nil {
		t.Fatal("sleeping pet shouldn't play")
	}

	p.Advance(t0.Add(time.Hour), 1)
	if !p.Asleep || p.Energy < 65 {
		t.Fatalf("expected asleep and recovering, energy=%.1f", p.Energy)
	}

	events := p.Advance(t0.Add(2*time.Hour+time.Minute), 1)
	if p.Asleep || !hasEvent(events, EventWake) {
		t.Fatal("pet should wake up when the sleep ends")
	}

	p.Energy = 95
	if _, err := p.Sleep(SleepOptions[0], t0); err == nil {
		t.Fatal("rested pet shouldn't sleep")
	}
}

func TestWakingEarlyMakesGrumpy(t *testing.T) {
	p := hatched()
	p.Energy = 30
	p.Happiness = 50
	_, _ = p.Sleep(SleepOptions[2], t0)
	if _, err := p.Wake(t0.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if p.Happiness != 40 || p.Asleep {
		t.Fatalf("expected grumpy awake pet, happiness=%.1f", p.Happiness)
	}
	if _, err := p.Wake(t0); err == nil {
		t.Fatal("can't wake an awake pet")
	}
}

func TestCollapseWhenExhausted(t *testing.T) {
	p := hatched()
	p.Energy = 1
	events := p.Advance(t0.Add(15*time.Minute), 1)
	if !p.Asleep || !hasEvent(events, EventCollapse) || p.CareMistakes != 1 {
		t.Fatalf("expected collapse, asleep=%v mistakes=%d", p.Asleep, p.CareMistakes)
	}
}

func TestPoopSicknessAndMedicine(t *testing.T) {
	p := hatched()
	p.Digest = 120

	events := p.Advance(t0.Add(8*time.Hour), 1)
	if p.Poop != 3 || !hasEvent(events, EventPoop) {
		t.Fatalf("expected 3 poops, got %d", p.Poop)
	}
	if !p.Sick || !hasEvent(events, EventSick) {
		t.Fatal("leaving poop around should make the pet sick")
	}

	if _, err := p.Clean(t0); err != nil || p.Poop != 0 {
		t.Fatalf("clean failed: %v", err)
	}
	if _, err := p.Clean(t0); err == nil {
		t.Fatal("nothing left to clean")
	}
	if _, err := p.Medicate(t0); err != nil || p.Sick {
		t.Fatalf("medicine failed: %v", err)
	}
	if _, err := p.Medicate(t0); err == nil {
		t.Fatal("healthy pet shouldn't take medicine")
	}
}

func TestAdultForms(t *testing.T) {
	cases := []struct {
		mistakes int
		weight   float64
		want     Form
	}{
		{0, 40, FormAngel},
		{4, 40, FormClassic},
		{8, 40, FormGremlin},
		{0, 90, FormChonk},
	}
	for _, c := range cases {
		p := NewPet("Grown", t0.Add(-72*time.Hour+Step))
		p.Stage = StageTeen
		p.LastUpdate = t0
		p.CareMistakes = c.mistakes
		p.Weight = c.weight
		events := p.Advance(t0.Add(Step), 1)
		if p.Stage != StageAdult || p.Form != c.want || !hasEvent(events, EventEvolution) {
			t.Errorf("mistakes=%d weight=%.0f: got %s/%s, want adult/%s", c.mistakes, c.weight, p.Stage, p.Form, c.want)
		}
	}
}

func TestStarvationCause(t *testing.T) {
	p := hatched()
	p.Hunger = 100
	p.Health = 1
	p.Advance(t0.Add(time.Hour), 1)
	if p.IsAlive || p.CauseOfDeath != "starvation" {
		t.Fatalf("expected starvation, got alive=%v cause=%q", p.IsAlive, p.CauseOfDeath)
	}
	if _, err := p.Feed(Foods[0], t0); err == nil {
		t.Fatal("dead pets can't eat")
	}
	before := p.Age(t0.Add(48 * time.Hour))
	if before != p.Age(t0.Add(96*time.Hour)) {
		t.Fatal("age should freeze at death")
	}
}

func TestNeedsAndStatus(t *testing.T) {
	p := hatched()
	if len(p.Needs()) != 0 {
		t.Fatalf("fresh pet shouldn't need anything: %+v", p.Needs())
	}
	p.Sick = true
	p.Hunger = 80
	p.Poop = 2
	needs := p.Needs()
	if len(needs) != 3 || needs[0].Action != ActionMedicine || needs[1].Action != ActionFeed || needs[2].Action != ActionClean {
		t.Fatalf("unexpected needs %+v", needs)
	}
	if got := p.ShortStatus(); got != "🐣 Testy is sick!" {
		t.Fatalf("short status = %q", got)
	}
	if got := p.StatusLine(); !strings.Contains(got, "fullness 20 ·") {
		t.Fatalf("status line should show fullness (100 - hunger): %q", got)
	}
}

func TestFormatDuration(t *testing.T) {
	for d, want := range map[time.Duration]string{
		0:                           "0s",
		45 * time.Second:            "45s",
		3*time.Minute + time.Second: "3m 1s",
		2*time.Hour + 5*time.Minute: "2h 5m",
		50 * time.Hour:              "2d 2h",
		30 * time.Minute:            "30m",
		8 * time.Hour:               "8h",
		-time.Minute:                "0s",
	} {
		if got := FormatDuration(d); got != want {
			t.Errorf("FormatDuration(%s) = %q, want %q", d, got, want)
		}
	}
}

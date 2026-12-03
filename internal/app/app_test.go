package app

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ezeoleaf/termagotchi/internal/game"
	"github.com/ezeoleaf/termagotchi/internal/storage"
	"github.com/gdamore/tcell/v2"
)

func TestSpritesKeepTheirShape(t *testing.T) {
	now := time.Now()
	stages := []game.Stage{game.StageEgg, game.StageBaby, game.StageChild, game.StageTeen, game.StageAdult}
	forms := []game.Form{game.FormClassic, game.FormAngel, game.FormChonk, game.FormGremlin}
	moods := []func(p *game.Pet){
		func(p *game.Pet) { p.Happiness, p.Hunger = 90, 10 },
		func(p *game.Pet) {},
		func(p *game.Pet) { p.Happiness = 5 },
		func(p *game.Pet) { p.Sick = true },
		func(p *game.Pet) { p.Asleep = true },
		func(p *game.Pet) { p.IsAlive = false },
	}

	for _, stage := range stages {
		for _, form := range forms {
			for i, mood := range moods {
				for frame := 0; frame < 6; frame++ {
					p := game.NewPet("x", now.Add(-time.Hour))
					p.Stage, p.Form = stage, form
					mood(p)

					lines := strings.Split(renderSprite(p, now, frame), "\n")
					for _, l := range lines {
						if len(l) != len(lines[0]) {
							t.Fatalf("%s/%s mood %d frame %d: uneven lines\n%s", stage, form, i, frame, strings.Join(lines, "\n"))
						}
						if strings.ContainsAny(l, "EM") {
							t.Fatalf("%s/%s: unreplaced face token in %q", stage, form, l)
						}
					}
				}
			}
		}
	}
}

func TestPoopIsShownBelowSprite(t *testing.T) {
	p := game.NewPet("x", time.Now().Add(-time.Hour))
	p.Stage = game.StageBaby
	p.Poop = 2
	if !strings.HasSuffix(renderSprite(p, time.Now(), 0), "💩 💩") {
		t.Fatal("expected poop below the sprite")
	}
}

// TestPlaySession drives the real UI on a simulated screen.
func TestPlaySession(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yml")
	now := time.Now()
	pet := game.NewPet("Tester", now.Add(-time.Hour))
	pet.Stage = game.StageBaby
	pet.Hunger = 60
	pet.LastUpdate = now
	save := &storage.Save{Pet: pet}

	a := New(save, Options{SavePath: path})
	screen := tcell.NewSimulationScreen("UTF-8")
	screen.SetSize(120, 40)
	a.tapp.SetScreen(screen)

	drawn := make(chan struct{})
	a.tapp.SetAfterDrawFunc(func(tcell.Screen) {
		a.tapp.SetAfterDrawFunc(nil)
		close(drawn)
	})

	done := make(chan error)
	go func() { done <- a.Run() }()
	<-drawn

	// waitFor polls on the UI goroutine until cond holds. Injected keys are
	// handled in order, so once a later key's effect shows up the earlier
	// keys have been processed too.
	waitFor := func(what string, cond func() bool) {
		t.Helper()
		for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
			var ok bool
			a.tapp.QueueUpdate(func() { ok = cond() }) // blocks until run
			if ok {
				return
			}
		}
		t.Fatalf("timed out waiting for %s", what)
	}
	key := func(k tcell.Key, r rune) { screen.InjectKey(k, r, tcell.ModNone) }

	feedList := a.byName[pageFeed].focus.(interface{ GetCurrentItem() int })
	key(tcell.KeyRune, 'f')
	key(tcell.KeyDown, 0)
	key(tcell.KeyDown, 0)
	key(tcell.KeyEnter, 0) // Salad
	waitFor("salad to be eaten", func() bool { return a.pet().Hunger < 50 })
	waitFor("selection to stay on salad", func() bool { return a.current == pageFeed && feedList.GetCurrentItem() == 2 })

	key(tcell.KeyCtrlH, 0)  // Backspace must not open help
	key(tcell.KeyRune, 'c') // nothing to clean
	waitFor("clean warning", func() bool { return a.flashWarn && strings.Contains(a.flash, "Nothing to clean") })
	waitFor("page unchanged by backspace", func() bool { return a.current == pageFeed })

	key(tcell.KeyRune, 'r')
	key(tcell.KeyRune, 'f') // ignored while the modal is open
	key(tcell.KeyRight, 0)  // select "Start over"
	key(tcell.KeyEnter, 0)
	waitFor("a new egg", func() bool { return a.pet().Name != "Tester" && a.pet().Stage == game.StageEgg })
	waitFor("old pet in graveyard", func() bool {
		return len(a.save.Graveyard) == 1 && a.save.Graveyard[0].Cause == "released"
	})

	key(tcell.KeyRune, 'q')
	if err := <-done; err != nil {
		t.Fatal(err)
	}

	saved, err := storage.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Pet.Stage != game.StageEgg || len(saved.Graveyard) != 1 || len(saved.Events) < 3 {
		t.Fatalf("unexpected save after quitting: %+v", saved)
	}
}

func TestStatColors(t *testing.T) {
	for v, want := range map[float64]string{100: "green", 75: "green", 74: "yellow", 50: "yellow", 49: "orange", 25: "orange", 24: "red", 0: "red"} {
		if got := statColor(v); got != want {
			t.Errorf("statColor(%.0f) = %s, want %s", v, got, want)
		}
	}
}

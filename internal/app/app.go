// Package app is the terminal UI. All game state is only touched from the
// tview event goroutine, so no locking is needed.
package app

import (
	"os"
	"os/signal"
	"syscall"
	"time"
	"unicode"

	"github.com/ezeoleaf/termagotchi/internal/game"
	"github.com/ezeoleaf/termagotchi/internal/storage"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const (
	autosaveInterval = 30 * time.Second
	flashDuration    = 5 * time.Second
)

type Options struct {
	SavePath string
	// Name for newly created pets; random when empty.
	Name string
}

type App struct {
	tapp *tview.Application
	opts Options
	save *storage.Save
	now  func() time.Time

	root   *tview.Pages // main layout plus modal overlays
	pages  *tview.Pages
	sprite *tview.TextView
	stats  *tview.TextView
	panel  *tview.Flex
	alert  *tview.TextView
	keys   *tview.TextView
	byName map[string]*page

	current    string
	frame      int
	dirty      bool
	modalOpen  bool
	flash      string
	flashWarn  bool
	flashUntil time.Time
	lastSave   time.Time
}

// New builds the UI around a loaded save. It creates a pet if there is none
// and applies the time that passed while the game was closed.
func New(save *storage.Save, opts Options) *App {
	a := &App{
		tapp:   tview.NewApplication(),
		opts:   opts,
		save:   save,
		now:    time.Now,
		byName: make(map[string]*page),
	}

	now := a.now()
	if save.Pet == nil {
		a.hatchNewPet(now)
	} else {
		save.AddEvents(save.Pet.CatchUp(now)...)
	}

	a.buildLayout()
	a.tapp.SetInputCapture(a.handleKey)
	a.show(pageStatus)
	return a
}

func (a *App) pet() *game.Pet { return a.save.Pet }

func (a *App) hatchNewPet(now time.Time) {
	name := a.opts.Name
	if name == "" {
		name = randomName()
	}
	a.save.Pet = game.NewPet(name, now)
	a.save.AddEvents(game.NewEvent(now, game.EventNew, "A new egg appeared! It will be called %s. 🥚", name))
}

// Run blocks until the user quits, then saves.
func (a *App) Run() error {
	a.tapp.SetRoot(a.root, true).EnableMouse(true)

	stop := make(chan struct{})
	go a.loop(stop)

	// Save when the terminal is closed or the process is terminated.
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGHUP, syscall.SIGTERM)
	go func() {
		<-sigs
		a.tapp.QueueUpdate(func() {
			_ = a.persist()
			a.tapp.Stop()
		})
	}()

	err := a.tapp.Run()
	close(stop)
	signal.Stop(sigs)

	a.advance()
	if serr := a.persist(); err == nil {
		err = serr
	}
	return err
}

func (a *App) loop(stop <-chan struct{}) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			a.tapp.QueueUpdateDraw(a.tick)
		}
	}
}

func (a *App) tick() {
	a.frame++
	a.advance()
	if a.now().Sub(a.lastSave) >= autosaveInterval {
		_ = a.persist()
	}
	a.render()
}

// advance brings the simulation up to date.
func (a *App) advance() {
	p := a.pet()
	before := p.LastUpdate
	a.save.AddEvents(p.Advance(a.now(), 1)...)
	if !p.LastUpdate.Equal(before) {
		a.dirty = true
	}
}

func (a *App) persist() error {
	a.lastSave = a.now()
	err := storage.Write(a.opts.SavePath, a.save)
	if err != nil {
		a.setFlash("Couldn't save: "+err.Error(), true)
	}
	return err
}

// do runs a player action, reports its outcome and saves.
func (a *App) do(action func(p *game.Pet, now time.Time) (game.Event, error)) {
	a.advance()
	ev, err := action(a.pet(), a.now())
	if err != nil {
		a.setFlash(err.Error(), true)
	} else {
		a.save.AddEvents(ev)
		a.setFlash(ev.Message, false)
	}
	a.dirty = true
	_ = a.persist()
	a.render()
}

func (a *App) setFlash(msg string, warn bool) {
	a.flash = capitalize(msg)
	a.flashWarn = warn
	a.flashUntil = a.now().Add(flashDuration)
}

func (a *App) handleKey(ev *tcell.EventKey) *tcell.EventKey {
	if a.modalOpen {
		return ev
	}

	switch ev.Key() {
	case tcell.KeyCtrlS:
		a.show(pageStatus)
	case tcell.KeyCtrlF:
		a.show(pageFeed)
	case tcell.KeyCtrlP:
		a.show(pagePlay)
	case tcell.KeyCtrlL:
		a.show(pageSleep)
	case tcell.KeyCtrlE:
		a.show(pageEvents)
	case tcell.KeyCtrlR:
		a.confirmRestart()
	case tcell.KeyF1:
		a.show(pageHelp)
	case tcell.KeyRune:
		switch ev.Rune() {
		case 's':
			a.show(pageStatus)
		case 'f':
			a.show(pageFeed)
		case 'p':
			a.show(pagePlay)
		case 'z':
			a.show(pageSleep)
		case 'e':
			a.show(pageEvents)
		case 'g':
			a.show(pageGraveyard)
		case '?':
			a.show(pageHelp)
		case 'c':
			a.do((*game.Pet).Clean)
		case 'm':
			a.do((*game.Pet).Medicate)
		case 'w':
			a.do((*game.Pet).Wake)
		case 'r':
			a.confirmRestart()
		case 'q':
			a.tapp.Stop()
		default:
			return ev
		}
	default:
		return ev
	}
	return nil
}

func (a *App) confirmRestart() {
	text := "Start over with a new egg?"
	if a.pet().IsAlive {
		text = "Release " + a.pet().Name + " and start over with a new egg?\n\nIt will be remembered in the graveyard."
	}

	modal := tview.NewModal().
		SetText(text).
		AddButtons([]string{"Cancel", "Start over"}).
		SetDoneFunc(func(_ int, label string) {
			a.root.RemovePage("modal")
			a.modalOpen = false
			if label == "Start over" {
				a.restart()
			}
			a.show(a.current)
		})

	a.modalOpen = true
	a.root.AddPage("modal", modal, true, true)
	a.tapp.SetFocus(modal)
}

func (a *App) restart() {
	now := a.now()
	a.advance()
	old := a.pet()
	a.save.Graveyard = append(a.save.Graveyard, old.Memorialize(now))
	a.save.AddEvents(game.NewEvent(now, game.EventRestart, "Said goodbye to %s.", old.Name))
	a.hatchNewPet(now)
	a.dirty = true
	_ = a.persist()
}

func capitalize(s string) string {
	r := []rune(s)
	if len(r) > 0 {
		r[0] = unicode.ToUpper(r[0])
	}
	return string(r)
}

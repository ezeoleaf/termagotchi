package app

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/ezeoleaf/termagotchi/internal/game"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const (
	pageStatus    = "Status"
	pageFeed      = "Feed"
	pagePlay      = "Play"
	pageSleep     = "Sleep"
	pageEvents    = "Events"
	pageGraveyard = "Graveyard"
	pageHelp      = "Help"

	panelWidth   = 34
	spriteHeight = 11
	barWidth     = 16
	clock        = "15:04"
)

type page struct {
	focus  tview.Primitive
	render func()
}

type listItem struct {
	main, secondary string
	action          func()
}

var needKeys = map[game.Action]string{
	game.ActionFeed:     "f",
	game.ActionPlay:     "p",
	game.ActionSleep:    "z",
	game.ActionClean:    "c",
	game.ActionMedicine: "m",
	game.ActionRestart:  "r",
}

var eventIcons = map[game.EventType]string{
	game.EventNew:       "🥚",
	game.EventHatch:     "🐣",
	game.EventEvolution: "🌟",
	game.EventFeed:      "🍴",
	game.EventPlay:      "🎮",
	game.EventSleep:     "😴",
	game.EventWake:      "⏰",
	game.EventClean:     "🧹",
	game.EventMedicine:  "💊",
	game.EventPoop:      "💩",
	game.EventSick:      "🤒",
	game.EventCollapse:  "😵",
	game.EventWarning:   "⚠️",
	game.EventDeath:     "💔",
	game.EventRestart:   "🔄",
	game.EventProgress:  "⏳",
}

func (a *App) buildLayout() {
	a.sprite = tview.NewTextView().SetTextAlign(tview.AlignCenter)
	a.stats = tview.NewTextView().SetDynamicColors(true)
	a.panel = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(a.sprite, spriteHeight, 0, false).
		AddItem(a.stats, 0, 1, false)
	a.panel.SetBorder(true)

	a.pages = tview.NewPages()
	a.addTextPage(pageStatus, a.statusText)
	a.addListPage(pageFeed, a.feedItems)
	a.addListPage(pagePlay, a.playItems)
	a.addListPage(pageSleep, a.sleepItems)
	a.addTextPage(pageEvents, a.eventsText)
	a.addTextPage(pageGraveyard, a.graveyardText)
	a.addTextPage(pageHelp, func() string { return helpText })

	a.alert = tview.NewTextView().SetDynamicColors(true)
	a.keys = tview.NewTextView().SetDynamicColors(true)

	body := tview.NewFlex().
		AddItem(a.panel, panelWidth, 0, false).
		AddItem(a.pages, 0, 1, true)
	main := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(body, 0, 1, true).
		AddItem(a.alert, 1, 0, false).
		AddItem(a.keys, 1, 0, false)
	a.root = tview.NewPages().AddPage("main", main, true, true)
}

func (a *App) addTextPage(name string, text func() string) {
	view := tview.NewTextView().SetDynamicColors(true).SetWordWrap(true)
	view.SetBorder(true).SetTitle(" " + name + " ")

	last := ""
	a.addPage(name, view, view, func() {
		// Only replace changed text, so scrolling isn't disturbed.
		if s := text(); s != last {
			view.SetText(s)
			last = s
		}
	})
}

func (a *App) addListPage(name string, items func() ([]listItem, string)) {
	list := tview.NewList().
		ShowSecondaryText(true).
		SetHighlightFullLine(true).
		SetSecondaryTextColor(tcell.ColorGray).
		SetSelectedTextColor(tcell.ColorBlack).
		SetSelectedBackgroundColor(tcell.ColorYellow)
	hint := tview.NewTextView().SetDynamicColors(true).SetWordWrap(true)
	box := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(list, 0, 1, true).
		AddItem(hint, 3, 0, false)
	box.SetBorder(true).SetTitle(" " + name + " ")

	a.addPage(name, box, list, func() {
		entries, tip := items()
		fillList(list, entries)
		hint.SetText(tip)
	})
}

func (a *App) addPage(name string, root, focus tview.Primitive, render func()) {
	a.pages.AddPage(name, root, true, false)
	a.byName[name] = &page{focus: focus, render: render}
}

// fillList replaces the items while keeping the selection where it was.
func fillList(list *tview.List, items []listItem) {
	cur := list.GetCurrentItem()
	list.Clear()
	for i, it := range items {
		var shortcut rune
		if i < 9 {
			shortcut = rune('1' + i)
		}
		list.AddItem(it.main, it.secondary, shortcut, it.action)
	}
	if cur < list.GetItemCount() {
		list.SetCurrentItem(cur)
	}
}

func (a *App) show(name string) {
	a.current = name
	a.pages.SwitchToPage(name)
	pg := a.byName[name]
	pg.render()
	a.tapp.SetFocus(pg.focus)
	a.render()
}

// render refreshes the always-visible widgets, and the current page when the
// game state changed.
func (a *App) render() {
	now := a.now()
	p := a.pet()
	a.panel.SetTitle(" " + tview.Escape(capitalize(p.Title())) + " ")
	a.sprite.SetText(renderSprite(p, now, a.frame))
	a.stats.SetText(a.statsText(now))
	a.alert.SetText(a.alertText(now))
	a.keys.SetText(a.keysText())
	if a.dirty {
		a.byName[a.current].render()
		a.dirty = false
	}
}

// statColor grades a stat (higher is always better) from green to red.
func statColor(v float64) string {
	switch {
	case v >= 75:
		return "green"
	case v >= 50:
		return "yellow"
	case v >= 25:
		return "orange"
	default:
		return "red"
	}
}

func statBar(label string, v float64) string {
	filled := int(math.Round(v / 100 * barWidth))
	color := statColor(v)
	return fmt.Sprintf("%-10s[%s]%s[gray]%s[%s] %3.0f[-]\n",
		label, color, strings.Repeat("█", filled), strings.Repeat("░", barWidth-filled), color, v)
}

func weightNote(p *game.Pet) string {
	switch {
	case p.Overweight():
		return " [orange](heavy)[-]"
	case p.Underweight():
		return " [orange](thin)[-]"
	}
	return ""
}

func (a *App) statsText(now time.Time) string {
	p := a.pet()
	var b strings.Builder

	if p.IsAlive && p.Stage != game.StageEgg {
		b.WriteString(statBar("Fullness", p.Fullness()))
		b.WriteString(statBar("Happiness", p.Happiness))
		b.WriteString(statBar("Health", p.Health))
		b.WriteString(statBar("Energy", p.Energy))
		b.WriteString("\n")
	}

	fmt.Fprintf(&b, "Weight    %.1fg%s\n", p.Weight, weightNote(p))
	fmt.Fprintf(&b, "Age       %s\n", game.FormatDuration(p.Age(now)))
	if next, at, ok := p.NextStage(); ok && p.IsAlive {
		label := "Becomes a " + string(next)
		if p.Stage == game.StageEgg {
			label = "Hatches"
		}
		fmt.Fprintf(&b, "%s in %s\n", label, game.FormatDuration(at.Sub(now)))
	}
	if p.Sick {
		b.WriteString("[red]🤒 Sick[-] · m for medicine\n")
	}
	if p.Asleep {
		fmt.Fprintf(&b, "💤 Asleep until %s · w wakes\n", p.SleepUntil.Format(clock))
	}
	if !p.IsAlive {
		fmt.Fprintf(&b, "[red]Died of %s[-]\n", p.CauseOfDeath)
	}
	return b.String()
}

func (a *App) alertText(now time.Time) string {
	if a.flash != "" && now.Before(a.flashUntil) {
		color := "green"
		if a.flashWarn {
			color = "orange"
		}
		return fmt.Sprintf("[%s]%s[-]", color, tview.Escape(a.flash))
	}

	p := a.pet()
	name := tview.Escape(p.Name)
	if !p.IsAlive {
		return fmt.Sprintf("[red]%s has passed away. Press r to start over.[-]", name)
	}

	needs := p.Needs()
	if len(needs) == 0 {
		switch mood := p.Mood(); {
		case p.Stage == game.StageEgg:
			return "The egg feels warm..."
		case mood == game.MoodSleeping:
			return name + " is sleeping peacefully."
		case mood == game.MoodHappy:
			return name + " is happy!"
		default:
			return name + " is doing fine."
		}
	}

	parts := make([]string, len(needs))
	for i, n := range needs {
		parts[i] = fmt.Sprintf("%s (%s)", n.Text, needKeys[n.Action])
	}
	return fmt.Sprintf("[yellow]%s %s[-]", name, strings.Join(parts, ", "))
}

func (a *App) keysText() string {
	keys := []struct{ key, rest, page string }{
		{"s", "tatus", pageStatus},
		{"f", "eed", pageFeed},
		{"p", "lay", pagePlay},
		{"z", " sleep", pageSleep},
		{"c", "lean", ""},
		{"m", "eds", ""},
		{"w", "ake", ""},
		{"e", "vents", pageEvents},
		{"g", "raves", pageGraveyard},
		{"?", " help", pageHelp},
		{"r", "estart", ""},
		{"q", "uit", ""},
	}
	parts := make([]string, len(keys))
	for i, k := range keys {
		if k.page != "" && k.page == a.current {
			parts[i] = "[black:yellow]" + k.key + k.rest + "[-:-]"
		} else {
			parts[i] = "[yellow]" + k.key + "[-]" + k.rest
		}
	}
	return strings.Join(parts, " ")
}

// blockedHint explains why actions can't be taken right now, or returns tip.
func (a *App) blockedHint(tip string) string {
	p := a.pet()
	name := tview.Escape(p.Name)
	switch {
	case !p.IsAlive:
		return fmt.Sprintf("[red]%s has passed away. Press r to start over.[-]", name)
	case p.Stage == game.StageEgg:
		return "The egg hasn't hatched yet."
	case p.Asleep:
		return fmt.Sprintf("%s is sleeping until %s. Press w to wake it up early (it'll be grumpy).", name, p.SleepUntil.Format(clock))
	}
	return "[gray]" + tip + "[-]"
}

func (a *App) feedItems() ([]listItem, string) {
	p, now := a.pet(), a.now()
	items := make([]listItem, 0, len(game.Foods))
	for _, f := range game.Foods {
		ex := p.Excitement(game.FoodKey(f), now)
		sec := fmt.Sprintf("full +%.0f · happy +%.0f · +%.1fg", f.Nutrition, f.Happiness*ex, f.WeightGain)
		if f.Treat {
			sec += " · treat"
		}
		if ex < 1 {
			sec += " · [orange]bored[-]"
		}
		items = append(items, listItem{f.Icon + " " + f.Name, sec, func() {
			a.do(func(p *game.Pet, now time.Time) (game.Event, error) { return p.Feed(f, now) })
		}})
	}
	return items, a.blockedHint("Repeating a food within 30 minutes is less exciting. Treats are bad for an overweight pet.")
}

func (a *App) playItems() ([]listItem, string) {
	p, now := a.pet(), a.now()
	items := make([]listItem, 0, len(game.Games))
	for _, g := range game.Games {
		ex := p.Excitement(game.GameKey(g), now)
		main := g.Icon + " " + g.Name
		if p.Energy < g.EnergyCost {
			main = "[gray]" + main + " (too tired)[-]"
		}
		sec := fmt.Sprintf("happy +%.0f · energy -%.0f · -%.1fg", g.Happiness*ex, g.EnergyCost, g.WeightLoss)
		if ex < 1 {
			sec += " · [orange]bored[-]"
		}
		items = append(items, listItem{main, sec, func() {
			a.do(func(p *game.Pet, now time.Time) (game.Event, error) { return p.Play(g, now) })
		}})
	}
	return items, a.blockedHint("Playing makes your pet hungry. Repeating a game within 30 minutes is less fun.")
}

func (a *App) sleepItems() ([]listItem, string) {
	p, now := a.pet(), a.now()
	var items []listItem
	if p.Asleep {
		items = append(items, listItem{"⏰ Wake up", "sleeping until " + p.SleepUntil.Format(clock), func() {
			a.do((*game.Pet).Wake)
		}})
	}
	for _, s := range game.SleepOptions {
		sec := fmt.Sprintf("%s · wakes around %s", game.FormatDuration(s.Duration), now.Add(s.Duration).Format(clock))
		items = append(items, listItem{s.Icon + " " + s.Name, sec, func() {
			a.do(func(p *game.Pet, now time.Time) (game.Event, error) { return p.Sleep(s, now) })
		}})
	}
	if p.Asleep {
		return items, a.blockedHint("")
	}
	return items, a.blockedHint(fmt.Sprintf("Sleep restores energy over time and slows hunger. Energy: %.0f/100.", p.Energy))
}

func ago(now, t time.Time) string {
	if t.IsZero() {
		return "never"
	}
	return game.FormatDuration(now.Sub(t)) + " ago"
}

func (a *App) statusText() string {
	p, now := a.pet(), a.now()
	var b strings.Builder
	row := func(label, format string, args ...any) {
		fmt.Fprintf(&b, "[yellow]%-14s[-] %s\n", label, fmt.Sprintf(format, args...))
	}

	row("Name", "%s %s", p.Icon(), tview.Escape(p.Name))
	stage := string(p.Stage)
	if p.Form != game.FormNone {
		stage += " (" + string(p.Form) + ")"
	}
	row("Stage", "%s", stage)
	row("Mood", "%s", p.Mood())
	row("Born", "%s (%s)", p.Created.Format("Jan 02 15:04"), ago(now, p.Created))
	row("Weight", "%.1fg%s (healthy %.0f–%.0fg)", p.Weight, weightNote(p), game.MinHealthyWeight, game.MaxHealthyWeight)
	row("Care mistakes", "%d", p.CareMistakes)
	b.WriteString("\n")
	row("Last fed", "%s", ago(now, p.LastFed))
	row("Last played", "%s", ago(now, p.LastPlay))
	row("Last slept", "%s", ago(now, p.LastSleep))
	b.WriteString("\n")

	switch {
	case !p.IsAlive:
		fmt.Fprintf(&b, "%s died of %s on %s.\n", tview.Escape(p.Name), p.CauseOfDeath, p.DiedAt.Format("Jan 02 15:04"))
	case p.Stage == game.StageTeen:
		b.WriteString("[gray]Teens grow into different adults depending on how they were raised:\n" +
			"few care mistakes make an angel, many make a gremlin, and too many snacks make a chonk.[-]\n")
	case p.Stage == game.StageEgg:
		b.WriteString("[gray]Eggs don't need anything. Wait for it to hatch![-]\n")
	}
	return b.String()
}

func (a *App) eventsText() string {
	events := a.save.Events
	if len(events) == 0 {
		return "No events yet."
	}
	var b strings.Builder
	for i := len(events) - 1; i >= 0; i-- {
		e := events[i]
		icon, ok := eventIcons[e.Type]
		if !ok {
			icon = "📝"
		}
		fmt.Fprintf(&b, "[gray]%s[-]  %s %s\n", e.Time.Format("Jan 02 15:04"), icon, tview.Escape(e.Message))
	}
	return b.String()
}

func (a *App) graveyardText() string {
	graves := a.save.Graveyard
	if len(graves) == 0 {
		return "[gray]No pets here yet. Let's keep it that way.[-]"
	}
	var b strings.Builder
	for i := len(graves) - 1; i >= 0; i-- {
		m := graves[i]
		stage := string(m.Stage)
		if m.Form != game.FormNone {
			stage = string(m.Form) + " " + stage
		}
		fmt.Fprintf(&b, "🪦 [::b]%s[::-], %s, lived %s\n   [gray]%s → %s · %s[-]\n\n",
			tview.Escape(m.Name), stage, game.FormatDuration(m.Died.Sub(m.Born)),
			m.Born.Format("Jan 02 2006"), m.Died.Format("Jan 02 2006"), m.Cause)
	}
	return b.String()
}

const helpText = `[yellow::b]Termagotchi[-::-]
Take care of a little pet that lives in your terminal. It keeps living while the game is closed (at a slower pace), so check in now and then.

[yellow::b]Stats[-::-]
All four stats run from 0 (bad, red) to 100 (good, green).
• Fullness: 100 is full, 0 is starving. Starving hurts health.
• Happiness: drops over time, faster when hungry, exhausted or dirty.
• Health: drops when starving, sick, miserable or underweight. At 0 your pet dies.
• Energy: used up by playing. At 0 your pet collapses and sleeps.
• Weight: food adds it, games burn it. Stay between 25g and 70g.

[yellow::b]Growing up[-::-]
Egg (10 min) → Baby (4h) → Child (1 day) → Teen (3 days) → Adult. Adults take one of several forms depending on how well they were raised.

[yellow::b]Care[-::-]
• Food is digested over time and comes out as 💩. Clean it up (c): a dirty home makes your pet sad and eventually sick.
• Sick pets need medicine (m).
• Sleep takes real time. Waking a pet early (w) makes it grumpy.
• Repeating the same food or game within 30 minutes is less fun.
• Care mistakes (starving, collapsing, getting sick, leaving 3 💩 around) shape what your pet grows into.

[yellow::b]Keys[-::-]
s status · f feed · p play · z sleep · e events · g graveyard · ? or F1 help · c clean · m medicine · w wake · r restart · q or Ctrl+C quit. Use ↑/↓ and Enter, or 1-9, to pick from a list. Ctrl+S/F/P/L/E/R also work.

[yellow::b]From your shell[-::-]
termagotchi status prints a one-line summary; add --short for a compact one for your prompt or tmux status bar.

Progress is saved automatically.`

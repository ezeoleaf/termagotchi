package storage

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ezeoleaf/termagotchi/internal/game"
)

func TestMissingFile(t *testing.T) {
	s, err := Load(filepath.Join(t.TempDir(), "nope.yml"))
	if err != nil || s.Pet != nil {
		t.Fatalf("expected empty save, got %+v, %v", s, err)
	}
}

func TestRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "config.yml")
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	pet := game.NewPet("Ron", now)
	pet.Poop = 2
	pet.Recent = map[string]game.Recent{"food:Apple": {Last: now, Streak: 1}}
	in := &Save{
		Pet:       pet,
		Events:    []game.Event{{Type: game.EventNew, Message: "hi", Time: now}},
		Graveyard: []game.Memorial{{Name: "Ann", Stage: game.StageTeen, Born: now, Died: now, Cause: "illness"}},
	}
	if err := Write(path, in); err != nil {
		t.Fatal(err)
	}

	out, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if out.Version != currentVersion || out.Pet.Name != "Ron" || out.Pet.Poop != 2 ||
		out.Pet.Recent["food:Apple"].Streak != 1 || len(out.Events) != 1 || out.Graveyard[0].Name != "Ann" {
		t.Fatalf("round trip mismatch: %+v", out)
	}

	entries, _ := os.ReadDir(filepath.Dir(path))
	if len(entries) != 1 {
		t.Fatalf("temp files left behind: %v", entries)
	}
}

func TestAddEventsCaps(t *testing.T) {
	var s Save
	for i := 0; i < MaxEvents+10; i++ {
		s.AddEvents(game.Event{Message: "e"})
	}
	if len(s.Events) != MaxEvents {
		t.Fatalf("got %d events", len(s.Events))
	}
}

const legacyYAML = `app:
  last_login: 2025-08-02T10:00:00Z
  current_login: 2025-08-02T10:00:00Z
  save_directory: /tmp
tamagotchi:
  name: Leslie
  age: 2
  hunger: 40
  happiness: 70
  health: 90
  energy: 55
  weight: 52.5
  stage: baby
  created: 2025-07-31T10:00:00Z
  last_fed: 2025-08-02T09:00:00Z
  last_play: 2025-08-02T09:00:00Z
  last_sleep: 2025-08-02T09:00:00Z
  is_alive: true
`

func TestMigrateLegacy(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yml")
	if err := os.WriteFile(path, []byte(legacyYAML), 0o644); err != nil {
		t.Fatal(err)
	}

	s, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	p := s.Pet
	if p == nil || p.Name != "Leslie" || p.Stage != game.StageBaby || p.Hunger != 40 || p.Weight != 52.5 || !p.IsAlive {
		t.Fatalf("bad migration: %+v", p)
	}
	if !p.LastUpdate.Equal(time.Date(2025, 8, 2, 10, 0, 0, 0, time.UTC)) {
		t.Fatalf("LastUpdate should come from last_login, got %s", p.LastUpdate)
	}
	if backup, err := os.ReadFile(path + ".bak"); err != nil || string(backup) != legacyYAML {
		t.Fatalf("expected backup of legacy save: %v", err)
	}
}

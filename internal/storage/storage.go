// Package storage loads and saves the game state.
package storage

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/ezeoleaf/termagotchi/internal/game"
	"gopkg.in/yaml.v3"
)

const (
	currentVersion = 1
	// MaxEvents is how many events are kept in the save file.
	MaxEvents = 100
)

type Save struct {
	Version   int             `yaml:"version"`
	Pet       *game.Pet       `yaml:"pet"`
	Events    []game.Event    `yaml:"events,omitempty"`
	Graveyard []game.Memorial `yaml:"graveyard,omitempty"`
}

// AddEvents appends events, keeping only the most recent MaxEvents.
func (s *Save) AddEvents(events ...game.Event) {
	s.Events = append(s.Events, events...)
	if over := len(s.Events) - MaxEvents; over > 0 {
		s.Events = append([]game.Event(nil), s.Events[over:]...)
	}
}

// DefaultPath is <user config dir>/termagotchi/config.yml, unless
// TERMAGOTCHI_SAVE is set.
func DefaultPath() (string, error) {
	if p := os.Getenv("TERMAGOTCHI_SAVE"); p != "" {
		return p, nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "termagotchi", "config.yml"), nil
}

// Load reads the save file. A missing file yields an empty save (Pet == nil).
// Saves from before v1 are migrated, keeping a .bak copy of the original.
func Load(path string) (*Save, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return &Save{Version: currentVersion}, nil
	}
	if err != nil {
		return nil, err
	}

	var s Save
	if err := yaml.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	if s.Version == 0 {
		return migrateLegacy(path, data)
	}
	return &s, nil
}

// Write saves atomically, so a crash mid-write can't corrupt the save.
func Write(path string, s *Save) error {
	s.Version = currentVersion
	data, err := yaml.Marshal(s)
	if err != nil {
		return err
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".termagotchi-*.yml")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }() // no-op once renamed

	_, err = tmp.Write(data)
	if err == nil {
		err = tmp.Sync()
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// legacySave is the pre-v1 format, which only stored stats and the exit time.
type legacySave struct {
	App struct {
		LastLogin time.Time `yaml:"last_login"`
	} `yaml:"app"`
	Tamagotchi struct {
		Name      string    `yaml:"name"`
		Hunger    float64   `yaml:"hunger"`
		Happiness float64   `yaml:"happiness"`
		Health    float64   `yaml:"health"`
		Energy    float64   `yaml:"energy"`
		Weight    float64   `yaml:"weight"`
		Stage     string    `yaml:"stage"`
		Created   time.Time `yaml:"created"`
		LastFed   time.Time `yaml:"last_fed"`
		LastPlay  time.Time `yaml:"last_play"`
		LastSleep time.Time `yaml:"last_sleep"`
		IsAlive   bool      `yaml:"is_alive"`
	} `yaml:"tamagotchi"`
}

func migrateLegacy(path string, data []byte) (*Save, error) {
	var old legacySave
	if err := yaml.Unmarshal(data, &old); err != nil {
		return nil, fmt.Errorf("reading legacy save %s: %w", path, err)
	}

	backup := path + ".bak"
	if _, err := os.Stat(backup); errors.Is(err, fs.ErrNotExist) {
		if err := os.WriteFile(backup, data, 0o644); err != nil {
			return nil, fmt.Errorf("backing up legacy save: %w", err)
		}
	}

	s := &Save{Version: currentVersion}
	t := old.Tamagotchi
	if t.Name == "" || old.App.LastLogin.IsZero() {
		return s, nil // the old game never finished a session
	}

	stage := game.Stage(t.Stage)
	if stage == "" {
		stage = game.StageEgg
	}
	s.Pet = &game.Pet{
		Name:       t.Name,
		Stage:      stage,
		Hunger:     t.Hunger,
		Happiness:  t.Happiness,
		Health:     t.Health,
		Energy:     t.Energy,
		Weight:     t.Weight,
		Created:    t.Created,
		LastUpdate: old.App.LastLogin,
		LastFed:    t.LastFed,
		LastPlay:   t.LastPlay,
		LastSleep:  t.LastSleep,
		IsAlive:    t.IsAlive,
	}
	if stage == game.StageAdult {
		s.Pet.Form = game.FormClassic
	}
	if !t.IsAlive {
		s.Pet.DiedAt = old.App.LastLogin
		s.Pet.CauseOfDeath = "neglect"
	}
	return s, nil
}

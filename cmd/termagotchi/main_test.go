package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ezeoleaf/termagotchi/internal/game"
	"github.com/ezeoleaf/termagotchi/internal/storage"
)

func runCLI(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var out, errOut bytes.Buffer
	err := run(args, &out, &errOut)
	return out.String() + errOut.String(), err
}

func TestHelpAndVersion(t *testing.T) {
	if out, err := runCLI(t, "--help"); err != nil || !strings.Contains(out, "Usage:") {
		t.Fatalf("--help: %v\n%s", err, out)
	}
	if out, err := runCLI(t, "version"); err != nil || out != "termagotchi dev\n" {
		t.Fatalf("version: %v %q", err, out)
	}
	if _, err := runCLI(t, "bogus"); err == nil {
		t.Fatal("unknown commands should fail")
	}
}

func TestStatus(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yml")
	if out, _ := runCLI(t, "--save", path, "status"); !strings.Contains(out, "No pet yet") {
		t.Fatalf("unexpected output %q", out)
	}

	pet := game.NewPet("Ann", time.Now().Add(-time.Hour))
	pet.Stage = game.StageBaby
	pet.Hunger = 85
	if err := storage.Write(path, &storage.Save{Pet: pet}); err != nil {
		t.Fatal(err)
	}
	out, err := runCLI(t, "--save", path, "status", "--short")
	if err != nil || out != "🐣 Ann is hungry!\n" {
		t.Fatalf("status --short: %v %q", err, out)
	}
	if out, _ := runCLI(t, "--save", path, "status"); !strings.Contains(out, "Ann the baby") {
		t.Fatalf("status: %q", out)
	}
}

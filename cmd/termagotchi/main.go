package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/ezeoleaf/termagotchi/internal/app"
	"github.com/ezeoleaf/termagotchi/internal/storage"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

const usage = `Termagotchi: a tiny pet that lives in your terminal.

Usage:
  termagotchi [flags]                   start the game
  termagotchi [flags] status [--short]  print how your pet is doing
  termagotchi version                   print the version

Flags:
`

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "termagotchi:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("termagotchi", flag.ContinueOnError)
	fs.SetOutput(stderr)
	name := fs.String("name", "", "name for a new pet (default: random)")
	savePath := fs.String("save", "", "save file (default: $TERMAGOTCHI_SAVE or <config dir>/termagotchi/config.yml)")
	showVersion := fs.Bool("version", false, "print the version and exit")
	fs.Usage = func() {
		_, _ = fmt.Fprint(fs.Output(), usage)
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	if *showVersion || fs.Arg(0) == "version" {
		_, err := fmt.Fprintln(stdout, "termagotchi", version)
		return err
	}

	path := *savePath
	if path == "" {
		var err error
		if path, err = storage.DefaultPath(); err != nil {
			return err
		}
	}
	save, err := storage.Load(path)
	if err != nil {
		return err
	}

	switch fs.Arg(0) {
	case "":
		return app.New(save, app.Options{SavePath: path, Name: *name}).Run()
	case "status":
		return status(save, fs.Args()[1:], stdout, stderr)
	default:
		fs.Usage()
		return fmt.Errorf("unknown command %q", fs.Arg(0))
	}
}

// status prints a summary without writing the save file, so it's safe to run
// from a shell prompt while the game is open.
func status(save *storage.Save, args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("status", flag.ContinueOnError)
	fs.SetOutput(stderr)
	short := fs.Bool("short", false, "compact output for prompts and status bars")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	line := "No pet yet. Run termagotchi to get an egg!"
	if pet := save.Pet; pet != nil {
		pet.CatchUp(time.Now())
		line = pet.StatusLine()
		if *short {
			line = pet.ShortStatus()
		}
	}
	_, err := fmt.Fprintln(stdout, line)
	return err
}

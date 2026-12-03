# Termagotchi 🐾

A terminal-based Tamagotchi simulation written in Go, featuring a simple and hacky TUI interface.

## Features

- 🐾 **Digital pet care**: feed, play, put to sleep, clean up after and nurse your pet
- 🥚 **Life stages**: egg → baby → child → teen → adult, with four adult forms depending on how well it was raised
- ⏰ **Real-time life**: your pet keeps living while the game is closed (at a gentler pace)
- 💩 **Poop and sickness**: food gets digested, messes make it sad and eventually sick
- 🎭 **Animated sprites**: blinking, bouncing, snoozing, and a tombstone if things go wrong
- 🪦 **Graveyard**: past pets are remembered
- 💾 **Auto-save**: saved every 30 seconds, after every action, and when the terminal closes
- 🐚 **Shell integration**: `termagotchi status --short` for your prompt or tmux bar

## Installation

### Homebrew (recommended, after release)

```sh
brew tap ezeoleaf/tap
brew install termagotchi
```

### Download a Release

- Go to [Releases](https://github.com/ezeoleaf/termagotchi/releases) and download the binary for your OS.
- Unpack and move it to a directory in your `$PATH` (e.g., `/usr/local/bin`).

### Build from Source

#### Prerequisites

- Go 1.24.0 or later

```bash
git clone https://github.com/ezeoleaf/termagotchi.git
cd termagotchi
make build
./bin/termagotchi
```

## Usage

```sh
termagotchi                        # play
termagotchi --name Leslie          # name the next egg yourself
termagotchi status                 # 🐥 Leslie the child · fullness 65 · happiness 70 · health 92 · energy 64
termagotchi status --short         # 🐥 Leslie is hungry!
termagotchi --help
```

Add it to your prompt, e.g. in tmux: `set -g status-right '#(termagotchi status --short)'`.

### Controls

| Key | Action |
| --- | --- |
| `s` | Status details |
| `f` | Feed |
| `p` | Play |
| `z` | Sleep |
| `c` | Clean up 💩 |
| `m` | Give medicine |
| `w` | Wake up |
| `e` | Event log |
| `g` | Graveyard |
| `?` / `F1` | Help |
| `r` | Restart with a new egg |
| `q` / `Ctrl+C` | Quit |

Use `↑`/`↓` and `Enter`, or `1`-`9`, to pick from a list. The old `Ctrl+S/F/P/L/E/R` shortcuts still work.

## Game Mechanics

### Stats

All four stats run from 0 (bad) to 100 (good), and their bars go from red through orange and yellow to green.

- **Fullness**: 100 = full, 0 = starving. Starving hurts health.
- **Happiness**: drops over time, faster when hungry, exhausted or living in a mess.
- **Health**: drops when starving, sick, miserable or underweight. At 0 your pet dies.
- **Energy**: used by playing, restored by sleeping. At 0 your pet collapses into a nap.
- **Weight**: food adds it, games burn it. Stay between 25g and 70g.

A pet left completely alone lasts about 15 hours while the game is open. While the game is closed time passes at a fifth of the speed, so it survives a night or a weekend away, but not a week.

### Life Stages

1. **Egg** (first 10 minutes, needs nothing)
2. **Baby** (until 4 hours)
3. **Child** (until 1 day)
4. **Teen** (until 3 days)
5. **Adult**: 😇 angel (few care mistakes), 🐔 classic, 👹 gremlin (many care mistakes) or 🐷 chonk (overweight)

Care mistakes are things like letting it starve, collapse from exhaustion, get sick or leaving 3 💩 around.

### Care

- Food is digested over time and comes out as 💩. Clean it up!
- A messy home, extreme weight or starvation can make your pet sick. Sick pets need medicine.
- Sleep takes real time and slows hunger. Waking your pet early makes it grumpy.
- Repeating the same food or game within 30 minutes is less exciting.
- Treats (ice cream, chocolate) hurt an overweight pet.

## Configuration

The game automatically saves your progress to the path below. Use `--save <file>` or the `TERMAGOTCHI_SAVE` environment variable to use a different file. Saves from older versions are migrated automatically, and the original is kept as `config.yml.bak`.

- **macOS**: `~/Library/Application Support/termagotchi/config.yml`
- **Linux**: `~/.config/termagotchi/config.yml`
- **Windows**: `%APPDATA%\termagotchi\config.yml`

## Screenshots

Home

<img width="782" height="450" alt="image" src="https://github.com/user-attachments/assets/39cf86c2-a318-4140-8e07-ba252d38f3c3" />

Feed

<img width="785" height="448" alt="image" src="https://github.com/user-attachments/assets/58d7897f-c55a-42e0-8a5f-072ebce347e4" />

Play

<img width="782" height="450" alt="image" src="https://github.com/user-attachments/assets/edffe7be-4c00-4e03-8c4c-ca6e2ce6e2af" />


Help

<img width="1025" height="647" alt="image" src="https://github.com/user-attachments/assets/ccad0600-d168-4d6f-bb90-10fcd366d78f" />

## Development

### Project Structure

```
termagotchi/
├── cmd/termagotchi/main.go   # CLI: flags, status command
├── internal/
│   ├── game/                 # simulation rules (no UI, fully tested)
│   ├── storage/              # save file: atomic writes, migration
│   └── app/                  # tview terminal UI and sprites
├── Makefile
└── README.md
```

`make test` runs the test suite with the race detector; `make lint` runs golangci-lint.

### Dependencies

- `github.com/gdamore/tcell/v2`: Terminal UI framework
- `github.com/rivo/tview`: TUI components
- `gopkg.in/yaml.v3`: Configuration file handling

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## Acknowledgments

- Inspired by the classic Tamagotchi digital pet
- Built with the amazing `tview` TUI framework
- Thanks to the Go community for excellent libraries

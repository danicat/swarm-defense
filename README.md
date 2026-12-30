# Swarm Defense

[![Go Version](https://img.shields.io/badge/Go-1.27+-00ADD8?style=flat-or-square&logo=go)](https://go.dev)
[![Engine](https://img.shields.io/badge/Engine-Ebitengine-6c5ce7?style=flat-or-square)](https://ebitengine.org)

**Swarm Defense** is a feature-complete 2D tower defense survival game built entirely using the [Go programming language](https://go.dev) and the [Ebitengine](https://ebitengine.org) 2D game engine. 

What makes this game truly unique is its origin story: **every single line of code, sprite sheet, UI asset, save state utility, and sound effect was designed, developed, and compiled programmatically by an autonomous swarm of AI subagents** under the orchestration of a Swarm Coordinator.

> 📖 **Read the Story:** To understand the engineering architecture, agent dynamics, and full narrative behind how this game was built, read the published article: **[The Rise of the Subagents on danicat.dev](https://danicat.dev/posts/20260722-the-rise-of-the-subagents/)**.

---

## 🕹️ Game Features

*   **16-bit Retro Aesthetics:** Custom-designed 32x32 sprites with distinct 256-color palettes and multi-frame movement animations.
*   **Dual-Phase Gameplay:** 
    *   *Build Phase:* Strategically construct defensive structures and place tactical defender units.
    *   *Battle Phase:* Survive onslaughts of progressively harder waves of enemies.
*   **Diverse Entities:**
    *   **4 Playable Units** and **4 Buildable Defensive Structures**, each with unique properties and tactical positioning advantages.
    *   **8 Monster Wave Types**, concluding with a massive, challenging boss monster.
*   **Dynamic Audio Synthesis:** Sound effects (blips, shots, base damage, and enemy explosions) are synthesized **mathematically and programmatically** from pure sine, square, and triangle wave frequencies—no static audio assets required!
*   **Polished Interface:** Complete with a cinematic intro sequence, retro title screen, custom gameplay UI, victory screen, game-over screen, and local persistent high-score tracking.

---

## 🛠️ Codebase Architecture

The codebase was decomposed by the AI swarm into highly cohesive, specialized modules:

| File | Purpose |
| :--- | :--- |
| `internal/sim/` | Pure deterministic 60 Hz gameplay simulation (`Sim`, entities, pathfinding, wave progression) with zero Ebitengine or OS dependencies. |
| `main.go` | Entry point that initializes the OS window and launches the Ebitengine game loop. |
| `game.go` | Thin Ebitengine adapter polling input, stepping `internal/sim`, and dispatching audio and save events. |
| `sprites.go` | Procedural 32x32 bitmap sprite and tile generators compiled in memory at startup. |
| `sound.go` | Deterministic waveform synthesizer that pre-renders stereo PCM sound effects. |
| `ui.go` | Renders HUD overlays, pixel font text, retro menus, and entity views from read-only simulation state. |
| `save.go`, `save_desktop.go`, `save_wasm.go` | Platform-specific high-score persistence (atomic user config file on desktop, `localStorage` on WebAssembly). |

---

## 🚀 How to Run

### Prerequisites

To play Swarm Defense, you need **Go 1.27 or higher**.

### Run Locally

```bash
# Run on desktop
go run .

# Run tests with race detection
go test -race ./...

# Build for WebAssembly
GOOS=js GOARCH=wasm go build -o swarm-defense.wasm .
```

---

## 📄 License

This project is open-source and available under the Apache 2.0 License.

---

## Disclaimer

This is not an officially supported Google product.

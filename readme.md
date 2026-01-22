
# 🕹️ Turn-Based Combat Game (Go + raylib-go)

A simple turn-based tactics demo written in Go using the [raylib-go](https://github.com/gen2brain/raylib-go) binding. This project demonstrates core turn-based mechanics like attacking, enemy turns, and win/lose conditions in a minimalistic 2D setting.

---

## 🚀 Features

* Player vs Enemy combat with health bars.
* Turn-based attack mechanics.
* Win/Lose conditions and restart capability.
* Minimal raylib graphics (can be extended with textures).

---

## 🛠️ Setup Instructions

### Prerequisites

* **Go 1.18+** installed: [https://golang.org/dl/](https://golang.org/dl/)
* **raylib-go** dependencies installed. Follow setup instructions here:
  👉 [https://github.com/gen2brain/raylib-go](https://github.com/gen2brain/raylib-go)

### Install raylib-go

Make sure you have raylib and its dependencies installed. On most systems:

**macOS (Homebrew):**

```bash
brew install raylib
```

**Ubuntu/Linux:**

```bash
apt-get install libgl1-mesa-dev libxi-dev libxcursor-dev libxrandr-dev libxinerama-dev libwayland-dev libxkbcommon-dev
```

**Windows:**
Follow [raylib-go instructions](https://github.com/gen2brain/raylib-go?tab=readme-ov-file#windows) for detailed setup.

---

## 📦 Build & Run

Clone this repository and run:

```bash
go run main.go
```

To build an executable:

```bash
go build -o turnbasedgame main.go
./turnbasedgame
```

---

## 🎮 Controls & Gameplay

| Key     | Action                 |
| ------- | ---------------------- |
| `Enter` | Start the battle       |
| `A`     | Attack (player's turn) |
| `R`     | Restart after win/lose |
| `Esc`   | Exit the game window   |

* **Turn-based flow:** Player and enemy take turns.
* If the enemy's HP drops to 0, you win.
* If the player's HP drops to 0, you lose.

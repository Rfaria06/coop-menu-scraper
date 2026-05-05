# coop-menu

A terminal UI for browsing the daily menu at [COOP Restaurant Chur City West](https://www.coop-restaurant.ch/de/restaurantfinder/finderdetailpage.4461.html).

```
  COOP Restaurant  ·  Menüplan
 Mo 05.05  Di 06.05  Mi 07.05  Do 08.05  Fr 09.05
──────────────────────────────────────────────────
╭──────────────────────────────────────────────╮
│ Menü 1                            CHF 13.95  │
│                                              │
│ Kokosnuss-Linsen-Daal mit Basmatireis und    │
│ knackigem Marktsalat                         │
│                                              │
│ VEGAN                                        │
╰──────────────────────────────────────────────╯
...
```

## Requirements

- [Go](https://go.dev/dl/) 1.21 or later

## Installation

Clone the repo and install dependencies:

```sh
git clone https://github.com/Rfaria06/coop-menu-scraper.git
cd coop-menu-scraper
go mod download
```

## Build & Run

```sh
# Build binary
go build -o coop-menu .

# Run directly
./coop-menu

# Or build and run in one step
go run .
```

## Keybindings

| Key            | Action       |
| -------------- | ------------ |
| `←` / `h`      | Previous day |
| `→` / `l`      | Next day     |
| `↑` / `k`      | Scroll up    |
| `↓` / `j`      | Scroll down  |
| `q` / `Ctrl+C` | Quit         |

## Dependencies

| Package                                                               | Purpose                       |
| --------------------------------------------------------------------- | ----------------------------- |
| [charmbracelet/bubbletea](https://github.com/charmbracelet/bubbletea) | TUI framework                 |
| [charmbracelet/lipgloss](https://github.com/charmbracelet/lipgloss)   | Terminal styling              |
| [charmbracelet/bubbles](https://github.com/charmbracelet/bubbles)     | Spinner & viewport components |
| [PuerkitoBio/goquery](https://github.com/PuerkitoBio/goquery)         | HTML scraping                 |

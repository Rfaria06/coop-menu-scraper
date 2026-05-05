package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/Rfaria06/coop-menu-scraper/scraper"
	"github.com/charmbracelet/lipgloss"
)

// ─── Styles ───────────────────────────────────────────────────────────────────

var (
	coopRed     = lipgloss.Color("#E2001A")
	white       = lipgloss.Color("#FFFFFF")
	offWhite    = lipgloss.Color("#E5E5EA")
	muted       = lipgloss.Color("#636366")
	brightMuted = lipgloss.Color("#8E8E93")
	gold        = lipgloss.Color("#FFD60A")
	veganGreen  = lipgloss.Color("#30D158")
	vegGreen    = lipgloss.Color("#34C759")
	cardBorder  = lipgloss.Color("#3A3A3C")

	catPalette = []lipgloss.Color{
		"#0A84FF", "#FF9F0A", "#BF5AF2",
		"#FF453A", "#32D74B", "#FF6B35", "#5AC8FA",
	}
)

func catColor(num int) lipgloss.Color {
	if num >= 1 && num <= len(catPalette) {
		return catPalette[num-1]
	}
	return brightMuted
}

func formatTabDate(date string) string {
	t, err := time.Parse("02.01.2006", date)
	if err != nil {
		return date
	}
	days := [...]string{"So", "Mo", "Di", "Mi", "Do", "Fr", "Sa"}
	return days[t.Weekday()] + " " + t.Format("02.01")
}

// ─── View ─────────────────────────────────────────────────────────────────────

func (m model) View() string {
	if m.loading || !m.ready {
		return m.viewLoading()
	}
	if m.err != nil {
		return m.viewError()
	}
	return m.viewMenu()
}

func (m model) viewLoading() string {
	w, h := m.width, m.height
	if w == 0 {
		w = 80
	}
	if h == 0 {
		h = 24
	}
	return lipgloss.NewStyle().
		Width(w).Height(h).
		Align(lipgloss.Center, lipgloss.Center).
		Render(m.spinner.View() + "  Menü wird geladen…")
}

func (m model) viewError() string {
	return lipgloss.NewStyle().
		Width(m.width).Height(m.height).
		Align(lipgloss.Center, lipgloss.Center).
		Foreground(coopRed).
		Render("Fehler beim Laden: " + m.err.Error() + "\n\nq  zum Beenden")
}

func (m model) viewMenu() string {
	header := lipgloss.NewStyle().
		Background(coopRed).
		Foreground(white).
		Bold(true).
		Width(m.width).
		Padding(0, 2).
		Render("  COOP Restaurant  ·  Menüplan")

	return lipgloss.JoinVertical(lipgloss.Left,
		header,
		m.renderTabs(),
		m.viewport.View(),
		m.renderFooter(),
	)
}

func (m model) renderTabs() string {
	today := time.Now().Format("02.01.2006")
	var tabs []string

	for i, menu := range m.menus {
		label := formatTabDate(menu.Date)
		isToday := menu.Date == today
		isActive := i == m.activeDay

		var s lipgloss.Style
		switch {
		case isActive && isToday:
			s = lipgloss.NewStyle().Foreground(white).Background(coopRed).Bold(true).Padding(0, 2)
		case isActive:
			s = lipgloss.NewStyle().Foreground(coopRed).Bold(true).Underline(true).Padding(0, 2)
		case isToday:
			s = lipgloss.NewStyle().Foreground(coopRed).Padding(0, 2)
		default:
			s = lipgloss.NewStyle().Foreground(brightMuted).Padding(0, 2)
		}
		tabs = append(tabs, s.Render(label))
	}

	bar := lipgloss.JoinHorizontal(lipgloss.Top, tabs...)
	return lipgloss.NewStyle().
		BorderStyle(lipgloss.NormalBorder()).
		BorderBottom(true).BorderForeground(muted).
		Width(m.width).
		Render(bar)
}

func (m model) renderFooter() string {
	pct := int(m.viewport.ScrollPercent() * 100)
	right := lipgloss.NewStyle().Foreground(muted).Render(fmt.Sprintf("%d%%  ", pct))
	left := lipgloss.NewStyle().Foreground(brightMuted).Render("  ← → Tage wechseln   ↑ ↓ scrollen   q beenden")
	gap := m.width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 0 {
		gap = 0
	}
	return "\n" + left + strings.Repeat(" ", gap) + right
}

func (m model) renderItems() string {
	if m.activeDay >= len(m.menus) {
		return ""
	}
	w := m.width
	if w == 0 {
		w = 80
	}
	day := m.menus[m.activeDay]
	var cards []string
	for _, item := range day.Items {
		cards = append(cards, renderCard(item, w))
	}
	return strings.Join(cards, "\n")
}

func renderCard(item scraper.MenuItem, width int) string {
	const sideMargin = 1
	innerW := width - 4 - sideMargin*2
	if innerW < 10 {
		innerW = 10
	}

	catLabel := lipgloss.NewStyle().Foreground(catColor(item.CategoryNum)).Bold(true).Render(item.Category)
	priceLabel := lipgloss.NewStyle().Foreground(gold).Bold(true).Render("CHF " + item.Price)

	gap := innerW - lipgloss.Width(catLabel) - lipgloss.Width(priceLabel)
	if gap < 1 {
		gap = 1
	}
	headerRow := catLabel + strings.Repeat(" ", gap) + priceLabel

	desc := lipgloss.NewStyle().Foreground(offWhite).Width(innerW).Render(item.Description)

	parts := []string{headerRow, "", desc}

	if len(item.Dietary) > 0 {
		var badges []string
		for _, d := range item.Dietary {
			bg := veganGreen
			if d == "VEGETARISCH" {
				bg = vegGreen
			}
			badge := lipgloss.NewStyle().
				Background(bg).Foreground(white).
				Padding(0, 1).Bold(true).
				Render(d)
			badges = append(badges, badge)
		}
		parts = append(parts, "", lipgloss.JoinHorizontal(lipgloss.Top, badges...))
	}

	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(cardBorder).
		Padding(0, 1).
		Width(innerW).
		MarginLeft(sideMargin).MarginRight(sideMargin).
		Render(lipgloss.JoinVertical(lipgloss.Left, parts...))
}

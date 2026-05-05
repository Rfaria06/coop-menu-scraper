package tui

import (
	"time"

	"github.com/Rfaria06/coop-menu-scraper/scraper"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	headerLines = 2 // header (1) + tabs with border (1)
	footerLines = 2 // blank line + footer
)

type menuLoadedMsg []scraper.DayMenu
type errMsg struct{ err error }

type model struct {
	menus     []scraper.DayMenu
	activeDay int
	loading   bool
	err       error
	spinner   spinner.Model
	viewport  viewport.Model
	width     int
	height    int
	ready     bool
}

func initialModel() model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(coopRed)
	return model{loading: true, spinner: s}
}

func fetchMenuCmd() tea.Msg {
	menus, err := scraper.Fetch()
	if err != nil {
		return errMsg{err}
	}
	return menuLoadedMsg(menus)
}

func (m model) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, fetchMenuCmd)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "left", "h":
			if !m.loading && m.activeDay > 0 {
				m.activeDay--
				m.viewport.SetContent(m.renderItems())
				m.viewport.GotoTop()
			}
		case "right", "l":
			if !m.loading && m.activeDay < len(m.menus)-1 {
				m.activeDay++
				m.viewport.SetContent(m.renderItems())
				m.viewport.GotoTop()
			}
		default:
			m.viewport, cmd = m.viewport.Update(msg)
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		vpHeight := m.height - headerLines - footerLines
		if vpHeight < 1 {
			vpHeight = 1
		}
		if !m.ready {
			m.viewport = viewport.New(m.width, vpHeight)
			m.viewport.Style = lipgloss.NewStyle()
			m.ready = true
		} else {
			m.viewport.Width = m.width
			m.viewport.Height = vpHeight
		}
		if !m.loading {
			m.viewport.SetContent(m.renderItems())
		}

	case menuLoadedMsg:
		m.loading = false
		m.menus = []scraper.DayMenu(msg)
		today := time.Now().Format("02.01.2006")
		for i, menu := range m.menus {
			if menu.Date == today {
				m.activeDay = i
				break
			}
		}
		if m.ready {
			m.viewport.SetContent(m.renderItems())
		}

	case errMsg:
		m.loading = false
		m.err = msg.err

	case spinner.TickMsg:
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}

	return m, cmd
}

func Run() error {
	p := tea.NewProgram(initialModel(), tea.WithAltScreen())
	_, err := p.Run()
	return err
}

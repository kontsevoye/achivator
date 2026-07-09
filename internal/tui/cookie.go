package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/kontsevoye/achivator/internal/config"
)

type cookieModel struct {
	input     textinput.Model
	cookie    string
	err       error
	done      bool
	cancelled bool
}

type baseURLModel struct {
	input     textinput.Model
	baseURL   string
	err       error
	done      bool
	cancelled bool
}

func SelectCookie() (string, error) {
	model := newCookieModel()
	finalModel, err := tea.NewProgram(model, tea.WithAltScreen()).Run()
	if err != nil {
		return "", err
	}

	model = finalModel.(cookieModel)
	if model.cancelled {
		return "", fmt.Errorf("operation cancelled")
	}
	if model.err != nil {
		return "", model.err
	}

	return model.cookie, nil
}

func SelectBaseURL() (string, error) {
	model := newBaseURLModel()
	finalModel, err := tea.NewProgram(model, tea.WithAltScreen()).Run()
	if err != nil {
		return "", err
	}

	model = finalModel.(baseURLModel)
	if model.cancelled {
		return "", fmt.Errorf("operation cancelled")
	}
	if model.err != nil {
		return "", model.err
	}

	return model.baseURL, nil
}

func newCookieModel() cookieModel {
	input := textinput.New()
	input.Placeholder = "s_company_id=1; s_session=...; s_stoken=..."
	input.Prompt = "Cookie: "
	input.Width = 90
	input.Focus()

	return cookieModel{input: input}
}

func newBaseURLModel() baseURLModel {
	input := textinput.New()
	input.Placeholder = "https://example.com"
	input.Prompt = "Base URL: "
	input.Width = 90
	input.Focus()

	return baseURLModel{input: input}
}

func (m cookieModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m baseURLModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m cookieModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.input.Width = max(30, msg.Width-16)
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			m.cancelled = true
			return m, tea.Quit
		case "enter":
			cookie := strings.TrimSpace(m.input.Value())
			if !strings.Contains(cookie, "s_stoken=") {
				m.err = fmt.Errorf("cookie must contain s_stoken")
				return m, nil
			}
			m.cookie = cookie
			m.err = nil
			m.done = true
			return m, tea.Quit
		}
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m baseURLModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.input.Width = max(30, msg.Width-16)
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			m.cancelled = true
			return m, tea.Quit
		case "enter":
			cfg, err := config.ApplyBaseURL(config.Config{}, m.input.Value())
			if err != nil {
				m.err = err
				return m, nil
			}
			m.baseURL = cfg.BaseURL
			m.err = nil
			m.done = true
			return m, tea.Quit
		}
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m cookieModel) View() string {
	title := titleStyle.Render("Portal cookie")
	help := mutedStyle.Render("Paste the full Cookie header. It must include s_stoken, s_company_id, and s_session. Enter confirms, Esc cancels.")
	errText := ""
	if m.err != nil {
		errText = "\n" + errorStyle.Render(m.err.Error())
	}

	return panelStyle.Render(fmt.Sprintf("%s\n\n%s\n\n%s%s", title, m.input.View(), help, errText))
}

func (m baseURLModel) View() string {
	title := titleStyle.Render("Portal base URL")
	help := mutedStyle.Render("Enter the portal origin, including scheme. Example: https://example.com. Enter confirms, Esc cancels.")
	errText := ""
	if m.err != nil {
		errText = "\n" + errorStyle.Render(m.err.Error())
	}

	return panelStyle.Render(fmt.Sprintf("%s\n\n%s\n\n%s%s", title, m.input.View(), help, errText))
}

var (
	titleStyle = lipgloss.NewStyle().Bold(true)
	mutedStyle = lipgloss.NewStyle().Faint(true)
	errorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("9"))
	panelStyle = lipgloss.NewStyle().Padding(1, 2)
)

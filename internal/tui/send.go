package tui

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/kontsevoye/achivator/internal/app"
	"github.com/kontsevoye/achivator/internal/config"
	"github.com/kontsevoye/achivator/internal/parser"
	"github.com/kontsevoye/achivator/internal/portalapi"
)

const sendProgressWorkerCount = 5

type startSendingMsg struct{}

type sendAchievementResult struct {
	achievement parser.Achievement
	response    portalapi.SendResult
	err         error
}

type sendResultMsg struct {
	index  int
	result sendAchievementResult
}

type sendModel struct {
	ctx          context.Context
	cfg          config.Config
	achievements []parser.Achievement
	send         app.SendAchievementFunc

	progress progress.Model
	viewport viewport.Model
	logLines []string
	results  []app.AchievementSendResult

	next      int
	inFlight  int
	completed int
	done      bool
	cancelled bool
}

func SendAchievements(
	ctx context.Context,
	cfg config.Config,
	achievements []parser.Achievement,
	send app.SendAchievementFunc,
) ([]app.AchievementSendResult, error) {
	model := newSendModel(ctx, cfg, achievements, send)
	finalModel, err := tea.NewProgram(model).Run()
	if err != nil {
		return nil, err
	}

	model = finalModel.(sendModel)
	if model.cancelled {
		return nil, fmt.Errorf("operation cancelled")
	}

	return model.results, nil
}

func newSendModel(ctx context.Context, cfg config.Config, achievements []parser.Achievement, send app.SendAchievementFunc) sendModel {
	bar := progress.New(progress.WithDefaultGradient(), progress.WithWidth(60))
	logView := viewport.New(80, 10)

	return sendModel{
		ctx:          ctx,
		cfg:          cfg,
		achievements: achievements,
		send:         send,
		progress:     bar,
		viewport:     logView,
		results:      make([]app.AchievementSendResult, len(achievements)),
	}
}

func (m sendModel) Init() tea.Cmd {
	return func() tea.Msg { return startSendingMsg{} }
}

func (m sendModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case startSendingMsg:
		cmd := m.startMoreSends()
		return m, cmd
	case tea.WindowSizeMsg:
		m.progress.Width = max(20, msg.Width-12)
		m.viewport.Width = max(20, msg.Width-4)
		m.viewport.Height = max(6, msg.Height-9)
	case sendResultMsg:
		m.inFlight--
		m.completed++
		m.results[msg.index] = app.AchievementSendResult{
			Achievement: msg.result.achievement,
			Response:    msg.result.response,
			Err:         msg.result.err,
		}
		m.appendLog(msg.result)
		if m.completed == len(m.achievements) {
			m.done = true
			return m, nil
		}

		cmd := m.startMoreSends()
		return m, cmd
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			m.cancelled = true
			return m, tea.Quit
		case "enter", "q", "esc":
			if m.done {
				return m, tea.Quit
			}
		}
	}

	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	return m, cmd
}

func (m sendModel) View() string {
	total := len(m.achievements)
	status := fmt.Sprintf("Sending %d/%d", m.completed, total)
	if m.done {
		status = fmt.Sprintf("Done %d/%d", m.completed, total)
	}

	percent := 0.0
	if total > 0 {
		percent = float64(m.completed) / float64(total)
	}

	help := "Sending..."
	if m.done {
		help = "Enter/q exits"
	}

	body := fmt.Sprintf(
		"%s\n\n%s\n\n%s\n\n%s",
		titleStyle.Render(status),
		m.progress.ViewAs(percent),
		m.viewport.View(),
		mutedStyle.Render(help),
	)

	return panelStyle.Render(body)
}

func (m *sendModel) startMoreSends() tea.Cmd {
	limit := sendProgressWorkerCount
	if len(m.achievements) < limit {
		limit = len(m.achievements)
	}

	commands := make([]tea.Cmd, 0, limit)
	for m.next < len(m.achievements) && m.inFlight < limit {
		index := m.next
		achievement := m.achievements[index]
		m.next++
		m.inFlight++
		commands = append(commands, sendAchievementCmd(m.ctx, m.cfg, achievement, index, m.send))
	}

	return tea.Batch(commands...)
}

func sendAchievementCmd(
	ctx context.Context,
	cfg config.Config,
	achievement parser.Achievement,
	index int,
	send app.SendAchievementFunc,
) tea.Cmd {
	return func() tea.Msg {
		response, err := send(ctx, cfg, achievement.ID)
		return sendResultMsg{
			index: index,
			result: sendAchievementResult{
				achievement: achievement,
				response:    response,
				err:         err,
			},
		}
	}
}

func (m *sendModel) appendLog(result sendAchievementResult) {
	line := fmt.Sprintf("#%d sent", result.achievement.ID)
	if result.err != nil {
		line = fmt.Sprintf("#%d failed: %v", result.achievement.ID, result.err)
	} else if result.response.StatusCode != http.StatusOK || !result.response.Status {
		line = strings.TrimSpace(fmt.Sprintf("#%d failed: HTTP %d %s", result.achievement.ID, result.response.StatusCode, result.response.Title))
	}

	m.logLines = append(m.logLines, line)
	m.viewport.SetContent(strings.Join(m.logLines, "\n"))
	m.viewport.GotoBottom()
}

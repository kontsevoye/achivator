package tui

import (
	"fmt"
	"io"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/kontsevoye/achivator/internal/parser"
)

type achievementItem struct {
	achievement parser.Achievement
	selected    bool
}

func (i achievementItem) FilterValue() string {
	return i.achievement.Name
}

type achievementModel struct {
	title        string
	achievements []parser.Achievement
	selected     map[int]bool
	list         list.Model
	mode         achievementMode
	done         bool
	cancelled    bool
}

type achievementMode int

const (
	achievementModeSelect achievementMode = iota
	achievementModeConfirm
)

func SelectAchievements(title string, achievements []parser.Achievement) ([]parser.Achievement, error) {
	model := newAchievementModel(title, achievements)
	finalModel, err := tea.NewProgram(model, tea.WithAltScreen()).Run()
	if err != nil {
		return nil, err
	}

	model = finalModel.(achievementModel)
	if model.cancelled {
		return nil, fmt.Errorf("operation cancelled")
	}

	return model.selectedAchievements(), nil
}

func newAchievementModel(title string, achievements []parser.Achievement) achievementModel {
	selected := make(map[int]bool, len(achievements))
	for _, achievement := range achievements {
		selected[achievement.ID] = true
	}

	model := achievementModel{
		title:        title,
		achievements: achievements,
		selected:     selected,
		mode:         achievementModeSelect,
	}
	model.list = list.New(model.listItems(), checkboxDelegate{}, 80, 14)
	model.list.Title = "Select achievements"
	model.list.SetFilteringEnabled(false)
	model.list.SetShowStatusBar(false)

	return model
}

func (m achievementModel) Init() tea.Cmd {
	return nil
}

func (m achievementModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.list.SetSize(msg.Width, max(8, msg.Height-5))
	case tea.KeyMsg:
		if m.mode == achievementModeConfirm {
			switch msg.String() {
			case "ctrl+c", "q":
				m.cancelled = true
				return m, tea.Quit
			case "esc", "n":
				m.mode = achievementModeSelect
				return m, nil
			case "enter", "y":
				m.done = true
				return m, tea.Quit
			}
			return m, nil
		}

		switch msg.String() {
		case "ctrl+c", "q", "esc":
			m.cancelled = true
			return m, tea.Quit
		case "enter":
			m.mode = achievementModeConfirm
			return m, nil
		case " ":
			m.toggleCurrent()
			return m, m.list.SetItems(m.listItems())
		case "a":
			m.toggleAll()
			return m, m.list.SetItems(m.listItems())
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m achievementModel) View() string {
	if m.mode == achievementModeConfirm {
		return m.confirmView()
	}

	header := fmt.Sprintf(
		"%s\n%s    %s",
		titleStyle.Render(m.title),
		mutedStyle.Render(fmt.Sprintf("Available: %d", len(m.achievements))),
		mutedStyle.Render(fmt.Sprintf("Selected: %d/%d", len(m.selectedAchievements()), len(m.achievements))),
	)
	help := mutedStyle.Render("space toggle - a toggle all - enter review - esc cancel")
	return panelStyle.Render(fmt.Sprintf("%s\n\n%s\n\n%s", header, m.list.View(), help))
}

func (m achievementModel) confirmView() string {
	selectedCount := len(m.selectedAchievements())
	body := fmt.Sprintf(
		"%s\n\n%s\n\n%s",
		titleStyle.Render("Confirm sending"),
		confirmQuestion(m.title, selectedCount),
		mutedStyle.Render("Enter/y sends - Esc/n returns to selection - q cancels"),
	)

	return panelStyle.Render(body)
}

func confirmQuestion(title string, selectedCount int) string {
	recipient := strings.TrimSpace(title)
	recipient = strings.TrimSuffix(recipient, "?")
	recipient = strings.TrimSpace(recipient)
	recipient = strings.TrimPrefix(recipient, "Наградить ")
	recipient = strings.TrimSpace(recipient)
	if recipient == "" {
		recipient = title
	}

	return fmt.Sprintf("Наградить %s with %d achievements?", recipient, selectedCount)
}

func (m achievementModel) selectedAchievements() []parser.Achievement {
	selected := make([]parser.Achievement, 0, len(m.achievements))
	for _, achievement := range m.achievements {
		if m.selected[achievement.ID] {
			selected = append(selected, achievement)
		}
	}

	return selected
}

func (m achievementModel) listItems() []list.Item {
	items := make([]list.Item, 0, len(m.achievements))
	for _, achievement := range m.achievements {
		items = append(items, achievementItem{
			achievement: achievement,
			selected:    m.selected[achievement.ID],
		})
	}

	return items
}

func (m *achievementModel) toggleCurrent() {
	item, ok := m.list.SelectedItem().(achievementItem)
	if !ok {
		return
	}
	m.selected[item.achievement.ID] = !m.selected[item.achievement.ID]
}

func (m *achievementModel) toggleAll() {
	selectedCount := 0
	for _, achievement := range m.achievements {
		if m.selected[achievement.ID] {
			selectedCount++
		}
	}

	selectAll := selectedCount == 0
	for _, achievement := range m.achievements {
		m.selected[achievement.ID] = selectAll
	}
}

type checkboxDelegate struct{}

func (d checkboxDelegate) Height() int  { return 1 }
func (d checkboxDelegate) Spacing() int { return 0 }

func (d checkboxDelegate) Update(tea.Msg, *list.Model) tea.Cmd {
	return nil
}

func (d checkboxDelegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	achievement, ok := item.(achievementItem)
	if !ok {
		return
	}

	cursor := " "
	if index == m.Index() {
		cursor = ">"
	}
	checked := " "
	if achievement.selected {
		checked = "x"
	}

	line := fmt.Sprintf("%s [%s] %s", cursor, checked, achievement.achievement.Name)
	if index == m.Index() {
		line = lipgloss.NewStyle().Bold(true).Render(line)
	}
	fmt.Fprint(w, line)
}

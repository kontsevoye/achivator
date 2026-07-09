package tui

import (
	"context"
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/kontsevoye/achivator/internal/config"
	"github.com/kontsevoye/achivator/internal/portalapi"
)

const employeeSearchDelay = 250 * time.Millisecond

type EmployeeSearcher interface {
	SearchEmployees(context.Context, config.Config, string) ([]portalapi.Employee, error)
}

type employeeFocus int

const (
	employeeFocusInput employeeFocus = iota
	employeeFocusList
)

type employeeItem struct {
	employee portalapi.Employee
}

func (i employeeItem) FilterValue() string {
	return i.employee.Name + " " + i.employee.Post
}

func (i employeeItem) Title() string {
	return i.employee.Name
}

func (i employeeItem) Description() string {
	if i.employee.Post == "" {
		return fmt.Sprintf("ID %d", i.employee.ID)
	}

	return fmt.Sprintf("%s - ID %d", i.employee.Post, i.employee.ID)
}

type employeeSearchResultMsg struct {
	query     string
	employees []portalapi.Employee
	err       error
}

type employeeModel struct {
	ctx      context.Context
	cfg      config.Config
	searcher EmployeeSearcher

	input textinput.Model
	list  list.Model
	focus employeeFocus

	query     string
	loading   bool
	err       error
	selected  portalapi.Employee
	done      bool
	cancelled bool
}

func SelectEmployee(ctx context.Context, cfg config.Config, searcher EmployeeSearcher) (portalapi.Employee, error) {
	model := newEmployeeModel(ctx, cfg, searcher)
	finalModel, err := tea.NewProgram(model, tea.WithAltScreen()).Run()
	if err != nil {
		return portalapi.Employee{}, err
	}

	model = finalModel.(employeeModel)
	if model.cancelled {
		return portalapi.Employee{}, fmt.Errorf("operation cancelled")
	}
	if model.err != nil {
		return portalapi.Employee{}, model.err
	}
	if model.selected.ID == 0 {
		return portalapi.Employee{}, fmt.Errorf("no employee selected")
	}

	return model.selected, nil
}

func newEmployeeModel(ctx context.Context, cfg config.Config, searcher EmployeeSearcher) employeeModel {
	input := textinput.New()
	input.Placeholder = "Type at least 2 letters"
	input.Prompt = "Search employee: "
	input.Width = 50
	input.Focus()

	delegate := list.NewDefaultDelegate()
	employees := list.New(nil, delegate, 80, 12)
	employees.Title = "Employees"
	employees.SetFilteringEnabled(false)
	employees.SetShowStatusBar(false)

	return employeeModel{
		ctx:      ctx,
		cfg:      cfg,
		searcher: searcher,
		input:    input,
		list:     employees,
		focus:    employeeFocusInput,
	}
}

func (m employeeModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m employeeModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.input.Width = max(20, msg.Width-20)
		m.list.SetSize(msg.Width, max(8, msg.Height-7))
	case employeeSearchResultMsg:
		if msg.query != m.query {
			return m, nil
		}
		m.loading = false
		if msg.err != nil {
			m.err = msg.err
			return m, nil
		}
		m.err = nil
		return m, m.list.SetItems(employeeItems(msg.employees))
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.cancelled = true
			return m, tea.Quit
		case "tab", "down":
			if m.focus == employeeFocusInput && len(m.list.Items()) > 0 {
				m.focus = employeeFocusList
				m.input.Blur()
				return m, nil
			}
		case "esc":
			if m.focus == employeeFocusList {
				m.focus = employeeFocusInput
				return m, m.input.Focus()
			}
			m.cancelled = true
			return m, tea.Quit
		case "enter":
			if m.focus == employeeFocusList {
				if item, ok := m.list.SelectedItem().(employeeItem); ok {
					m.selected = item.employee
					m.done = true
					return m, tea.Quit
				}
			}
		}
	}

	if m.focus == employeeFocusInput {
		previous := m.input.Value()
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		if m.input.Value() != previous {
			m.query = m.input.Value()
			if len([]rune(m.query)) < 2 {
				m.loading = false
				m.err = nil
				return m, tea.Batch(cmd, m.list.SetItems(nil))
			}
			m.loading = true
			m.err = nil
			return m, tea.Batch(cmd, searchEmployeesCmd(m.ctx, m.cfg, m.searcher, m.query))
		}

		return m, cmd
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m employeeModel) View() string {
	status := "Type 2+ letters; tab/down switches to results; esc returns to search"
	if m.loading {
		status = "Searching..."
	}
	if m.err != nil {
		status = m.err.Error()
	}

	return panelStyle.Render(fmt.Sprintf(
		"%s\n\n%s\n\n%s\n\n%s",
		titleStyle.Render("Select employee"),
		m.input.View(),
		m.list.View(),
		mutedStyle.Render(status),
	))
}

func searchEmployeesCmd(ctx context.Context, cfg config.Config, searcher EmployeeSearcher, query string) tea.Cmd {
	return tea.Tick(employeeSearchDelay, func(time.Time) tea.Msg {
		employees, err := searcher.SearchEmployees(ctx, cfg, query)
		return employeeSearchResultMsg{query: query, employees: employees, err: err}
	})
}

func employeeItems(employees []portalapi.Employee) []list.Item {
	items := make([]list.Item, 0, len(employees))
	for _, employee := range employees {
		items = append(items, employeeItem{employee: employee})
	}

	return items
}

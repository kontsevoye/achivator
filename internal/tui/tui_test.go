package tui

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/kontsevoye/achivator/internal/config"
	"github.com/kontsevoye/achivator/internal/parser"
	"github.com/kontsevoye/achivator/internal/portalapi"
)

func TestAchievementModelTogglesItemsAndConfirmsSelection(t *testing.T) {
	model := newAchievementModel("Reward Test User", []parser.Achievement{
		{ID: 42, Name: "Helpful"},
		{ID: 77, Name: "Fast"},
	})

	if got := selectedAchievementIDs(model.selectedAchievements()); !reflect.DeepEqual(got, []int{42, 77}) {
		t.Fatalf("selected IDs = %v, want all selected by default", got)
	}

	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeySpace})
	model = updated.(achievementModel)
	if got := selectedAchievementIDs(model.selectedAchievements()); !reflect.DeepEqual(got, []int{77}) {
		t.Fatalf("selected IDs after space = %v, want only second selected", got)
	}

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	model = updated.(achievementModel)
	if got := selectedAchievementIDs(model.selectedAchievements()); len(got) != 0 {
		t.Fatalf("selected IDs after toggle all off = %v, want none", got)
	}

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	model = updated.(achievementModel)
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(achievementModel)

	if model.mode != achievementModeConfirm {
		t.Fatalf("mode = %v, want confirm after enter", model.mode)
	}
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}})
	model = updated.(achievementModel)
	if !model.done {
		t.Fatal("done = false, want true after confirm")
	}
	if got := selectedAchievementIDs(model.selectedAchievements()); !reflect.DeepEqual(got, []int{42, 77}) {
		t.Fatalf("selected IDs after toggle all on = %v, want all selected", got)
	}
}

func TestAchievementModelShowsCountsAndCanReturnFromConfirm(t *testing.T) {
	model := newAchievementModel("Reward Test User?", []parser.Achievement{
		{ID: 42, Name: "Helpful"},
		{ID: 77, Name: "Fast"},
	})

	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeySpace})
	model = updated.(achievementModel)
	view := model.View()
	if !strings.Contains(view, "Available: 2") || !strings.Contains(view, "Selected: 1/2") {
		t.Fatalf("View = %q, want available and selected counts", view)
	}

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(achievementModel)
	if !strings.Contains(model.View(), "Reward Test User with 1 achievements?") {
		t.Fatalf("Confirm view = %q, want natural recipient confirmation", model.View())
	}

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
	model = updated.(achievementModel)
	if model.mode != achievementModeSelect {
		t.Fatalf("mode = %v, want return to selection after n", model.mode)
	}
}

func TestCookieModelAcceptsCookieWithStoken(t *testing.T) {
	model := newCookieModel()
	model.input.SetValue("foo=bar; s_stoken=cookie-token")

	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(cookieModel)

	if !model.done {
		t.Fatal("done = false, want true after valid cookie")
	}
	if model.cookie != "foo=bar; s_stoken=cookie-token" {
		t.Fatalf("cookie = %q, want entered cookie", model.cookie)
	}
}

func TestCookieModelRejectsCookieWithoutStoken(t *testing.T) {
	model := newCookieModel()
	model.input.SetValue("foo=bar")

	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(cookieModel)

	if model.done {
		t.Fatal("done = true, want prompt to stay open")
	}
	if model.err == nil || !strings.Contains(model.err.Error(), "s_stoken") {
		t.Fatalf("err = %v, want s_stoken validation", model.err)
	}
}

func TestCookieModelViewDocumentsRequiredCookieValues(t *testing.T) {
	view := newCookieModel().View()

	for _, want := range []string{"s_stoken", "s_company_id", "s_session"} {
		if !strings.Contains(view, want) {
			t.Fatalf("View = %q, want required cookie value %q", view, want)
		}
	}
}

func TestBaseURLModelAcceptsValidURL(t *testing.T) {
	model := newBaseURLModel()
	model.input.SetValue(" https://example.com ")

	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(baseURLModel)

	if !model.done {
		t.Fatal("done = false, want true after valid base URL")
	}
	if model.baseURL != "https://example.com" {
		t.Fatalf("baseURL = %q, want trimmed URL", model.baseURL)
	}
}

func TestBaseURLModelRejectsInvalidURL(t *testing.T) {
	model := newBaseURLModel()
	model.input.SetValue("example.com")

	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(baseURLModel)

	if model.done {
		t.Fatal("done = true, want prompt to stay open")
	}
	if model.err == nil || !strings.Contains(model.err.Error(), "scheme and host") {
		t.Fatalf("err = %v, want baseURL validation", model.err)
	}
}

func TestEmployeeModelAcceptsSearchResultsAndSelectsEmployee(t *testing.T) {
	model := newEmployeeModel(context.Background(), config.Config{}, fakeSearcher{})
	model.query = "al"

	updated, _ := model.Update(employeeSearchResultMsg{
		query: "al",
		employees: []portalapi.Employee{
			{ID: 1000001, Name: "Alex Example", Post: "Example Engineer"},
		},
	})
	model = updated.(employeeModel)

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyDown})
	model = updated.(employeeModel)
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(employeeModel)

	if !model.done {
		t.Fatal("done = false, want true after selecting employee")
	}
	if model.selected.ID != 1000001 {
		t.Fatalf("selected employee ID = %d, want 1000001", model.selected.ID)
	}
}

func TestEmployeeModelStoresSearchError(t *testing.T) {
	model := newEmployeeModel(context.Background(), config.Config{}, fakeSearcher{})
	model.query = "al"

	updated, _ := model.Update(employeeSearchResultMsg{
		query: "al",
		err:   errors.New("boom"),
	})
	model = updated.(employeeModel)

	if model.err == nil || model.err.Error() != "boom" {
		t.Fatalf("err = %v, want boom", model.err)
	}
}

func TestSendModelSchedulesEachAchievementOnce(t *testing.T) {
	achievements := make([]parser.Achievement, 30)
	for i := range achievements {
		achievements[i].ID = i + 1
	}
	var calls []int
	var model tea.Model = newSendModel(context.Background(), config.Config{}, achievements,
		func(_ context.Context, _ config.Config, id int) (portalapi.SendResult, error) {
			calls = append(calls, id)
			return portalapi.SendResult{StatusCode: 404, Title: "Страница не найдена"}, nil
		})

	pending := []tea.Cmd{model.Init()}
	for len(pending) > 0 {
		cmd := pending[0]
		pending = pending[1:]
		switch msg := cmd().(type) {
		case tea.BatchMsg:
			pending = append(pending, msg...)
		default:
			model, cmd = model.Update(msg)
			if cmd != nil {
				pending = append(pending, cmd)
			}
		}
	}
	if !reflect.DeepEqual(calls, selectedAchievementIDs(achievements)) {
		t.Fatalf("sent IDs = %v, want each selected ID once", calls)
	}
	if !strings.Contains(model.View(), "Done 30/30") {
		t.Fatal("expected final count of 30/30")
	}
	if !strings.Contains(model.View(), "HTTP 404") {
		t.Fatal("expected HTTP code in the failure log")
	}
}

func TestSendModelTracksProgressAndLog(t *testing.T) {
	model := newSendModel(context.Background(), config.Config{}, []parser.Achievement{
		{ID: 42, Name: "Helpful"},
		{ID: 77, Name: "Fast"},
	}, nil)

	updated, _ := model.Update(sendResultMsg{
		index: 0,
		result: sendAchievementResult{
			achievement: parser.Achievement{ID: 42, Name: "Helpful"},
			response: portalapi.SendResult{
				StatusCode: http.StatusOK,
				Status:     true,
				Title:      "OK",
			},
		},
	})
	model = updated.(sendModel)

	if model.completed != 1 {
		t.Fatalf("completed = %d, want 1", model.completed)
	}
	if !strings.Contains(model.logLines[0], "#42 sent") {
		t.Fatalf("logLines = %v, want sent line", model.logLines)
	}
	if !strings.Contains(model.View(), "Sending 1/2") {
		t.Fatalf("View = %q, want progress count", model.View())
	}

	updated, _ = model.Update(sendResultMsg{
		index: 1,
		result: sendAchievementResult{
			achievement: parser.Achievement{ID: 77, Name: "Fast"},
			err:         errors.New("boom"),
		},
	})
	model = updated.(sendModel)

	if !model.done {
		t.Fatal("done = false, want true after all sends finish")
	}
	if model.results[1].Err == nil || model.results[1].Err.Error() != "boom" {
		t.Fatalf("result err = %v, want boom", model.results[1].Err)
	}
	if !strings.Contains(model.logLines[1], "#77 failed: boom") {
		t.Fatalf("logLines = %v, want failed line", model.logLines)
	}
}

func selectedAchievementIDs(achievements []parser.Achievement) []int {
	ids := make([]int, 0, len(achievements))
	for _, achievement := range achievements {
		ids = append(ids, achievement.ID)
	}
	return ids
}

type fakeSearcher struct{}

func (fakeSearcher) SearchEmployees(context.Context, config.Config, string) ([]portalapi.Employee, error) {
	return nil, nil
}

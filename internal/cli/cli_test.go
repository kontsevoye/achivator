package cli

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/kontsevoye/achivator/internal/config"
	"github.com/kontsevoye/achivator/internal/parser"
	"github.com/kontsevoye/achivator/internal/portalapi"
)

func TestRunPrintsHelpAndDoesNotCallAPIWhenHelpRequested(t *testing.T) {
	api := &fakeAPI{html: `<div class="achieves-dock-item" data-id="42"></div>`}
	var stdout, stderr strings.Builder

	exitCode := Run(
		context.Background(),
		[]string{"--userId=1000001", "--simpleToken=token", "--cookie=cookie=value", "--baseURL=https://example.com", "--help"},
		mapLookup(nil),
		api,
		nil,
		&stdout,
		&stderr,
	)

	if exitCode != ExitSuccess {
		t.Fatalf("Exit code = %d, want %d", exitCode, ExitSuccess)
	}
	for _, want := range []string{
		"select achievements",
		"Usage:",
		"-u, --userId",
		"-s, --simpleToken",
		"-c, --cookie",
		"-n, --no-interaction",
		"-h, --help",
	} {
		if !strings.Contains(stdout.String(), want) {
			t.Fatalf("stdout = %q, want help text containing %q", stdout.String(), want)
		}
	}
	if strings.Contains(stdout.String(), "Achivator sends all available achievements") {
		t.Fatalf("stdout = %q, want default help text to describe interactive selection", stdout.String())
	}
	if stderr.String() != "" {
		t.Fatalf("stderr = %q, want empty stderr", stderr.String())
	}
	if api.loadCalls != 0 {
		t.Fatalf("loadCalls = %d, want API not called", api.loadCalls)
	}
}

func TestRunPrintsHelpAndReturnsUsageExitWhenBaseURLPromptUnavailable(t *testing.T) {
	api := &fakeAPI{html: `<div class="achieves-dock-item" data-id="42"></div>`}
	var stdout, stderr strings.Builder

	exitCode := Run(context.Background(), nil, mapLookup(nil), api, nil, &stdout, &stderr)

	if exitCode != ExitUsage {
		t.Fatalf("Exit code = %d, want %d", exitCode, ExitUsage)
	}
	if !strings.Contains(stdout.String(), "Usage:") ||
		!strings.Contains(stdout.String(), "ACHIVATOR_USER_ID") {
		t.Fatalf("stdout = %q, want help text with env names", stdout.String())
	}
	if !strings.Contains(stderr.String(), "baseURL is required when interactive base URL prompt is unavailable") {
		t.Fatalf("stderr = %q, want missing interactive base URL selector error", stderr.String())
	}
	if api.loadCalls != 0 {
		t.Fatalf("loadCalls = %d, want API not called", api.loadCalls)
	}
}

func TestRunUsesMixedOptionsAndEnvironment(t *testing.T) {
	api := &fakeAPI{html: `<div class="achieves-dock-item" data-id="42"></div>`}
	var stdout, stderr strings.Builder

	exitCode := Run(
		context.Background(),
		[]string{"--simpleToken=option-token", "-n"},
		mapLookup(map[string]string{
			"ACHIVATOR_USER_ID":  "1000001",
			"ACHIVATOR_COOKIE":   "cookie=value",
			"ACHIVATOR_BASE_URL": "https://example.com",
		}),
		api,
		nil,
		&stdout,
		&stderr,
	)

	if exitCode != ExitSuccess {
		t.Fatalf("Exit code = %d, want %d; stderr=%q", exitCode, ExitSuccess, stderr.String())
	}
	if api.lastConfig.UserID != 1000001 ||
		api.lastConfig.SimpleToken != "option-token" ||
		api.lastConfig.Cookie != "cookie=value" ||
		api.lastConfig.BaseURL != "https://example.com" ||
		!api.lastConfig.NoInteraction {
		t.Fatalf("lastConfig = %+v, want merged option/env config", api.lastConfig)
	}
	if !strings.Contains(stdout.String(), "Achievement #42 sent") {
		t.Fatalf("stdout = %q, want success line", stdout.String())
	}
}

func TestRunReturnsUsageWhenNoInteractionHasNoUserID(t *testing.T) {
	api := &fakeAPI{html: `<div class="achieves-dock-item" data-id="42"></div>`}
	var stdout, stderr strings.Builder

	exitCode := Run(
		context.Background(),
		[]string{"--cookie=cookie=value; s_stoken=token", "--baseURL=https://example.com", "-n"},
		mapLookup(nil),
		api,
		nil,
		&stdout,
		&stderr,
	)

	if exitCode != ExitUsage {
		t.Fatalf("Exit code = %d, want %d", exitCode, ExitUsage)
	}
	if !strings.Contains(stderr.String(), "userId is required in --no-interaction mode") {
		t.Fatalf("stderr = %q, want no-interaction userId error", stderr.String())
	}
	if api.loadCalls != 0 {
		t.Fatalf("loadCalls = %d, want API not called", api.loadCalls)
	}
}

func TestRunReturnsUsageWhenNoInteractionHasNoBaseURL(t *testing.T) {
	api := &fakeAPI{html: `<div class="achieves-dock-item" data-id="42"></div>`}
	var stdout, stderr strings.Builder

	exitCode := Run(
		context.Background(),
		[]string{"--userId=1000001", "--cookie=cookie=value; s_stoken=token", "-n"},
		mapLookup(nil),
		api,
		nil,
		&stdout,
		&stderr,
	)

	if exitCode != ExitUsage {
		t.Fatalf("Exit code = %d, want %d", exitCode, ExitUsage)
	}
	if !strings.Contains(stderr.String(), "baseURL") {
		t.Fatalf("stderr = %q, want no-interaction baseURL error", stderr.String())
	}
	if api.loadCalls != 0 {
		t.Fatalf("loadCalls = %d, want API not called", api.loadCalls)
	}
}

func TestRunWithOptionsSelectsEmployeeWhenUserIDMissing(t *testing.T) {
	api := &fakeAPI{html: `<div class="achieves-dock-item" data-id="42">Helpful</div>`}
	var stdout, stderr strings.Builder

	exitCode := RunWithOptions(
		context.Background(),
		[]string{"--cookie=cookie=value; s_stoken=token", "--baseURL=https://example.com", "-n=false"},
		mapLookup(nil),
		api,
		InteractiveOptions{
			SelectEmployee: func(ctx context.Context, cfg config.Config, searcher EmployeeSearcher) (portalapi.Employee, error) {
				if cfg.UserID != 0 {
					t.Fatalf("UserID = %d, want zero before interactive selection", cfg.UserID)
				}
				if cfg.BaseURL != "https://example.com" {
					t.Fatalf("BaseURL = %q, want configured base URL before interactive selection", cfg.BaseURL)
				}
				return portalapi.Employee{ID: 1000001, Name: "Alex Example"}, nil
			},
			SelectAchievements: func(title string, achievements []parser.Achievement) ([]parser.Achievement, error) {
				return achievements, nil
			},
		},
		nil,
		&stdout,
		&stderr,
	)

	if exitCode != ExitSuccess {
		t.Fatalf("Exit code = %d, want %d; stderr=%q", exitCode, ExitSuccess, stderr.String())
	}
	if api.lastConfig.UserID != 1000001 {
		t.Fatalf("lastConfig.UserID = %d, want selected employee ID", api.lastConfig.UserID)
	}
	if !strings.Contains(stdout.String(), "Achievement #42 sent") {
		t.Fatalf("stdout = %q, want success line", stdout.String())
	}
}

func TestRunWithOptionsPromptsForCookieWhenMissing(t *testing.T) {
	api := &fakeAPI{html: `<div class="achieves-dock-item" data-id="42">Helpful</div>`}
	var stdout, stderr strings.Builder

	exitCode := RunWithOptions(
		context.Background(),
		[]string{"--userId=1000001", "--baseURL=https://example.com"},
		mapLookup(nil),
		api,
		InteractiveOptions{
			SelectCookie: func() (string, error) {
				return "foo=bar; s_stoken=prompt-token", nil
			},
			SelectAchievements: func(title string, achievements []parser.Achievement) ([]parser.Achievement, error) {
				return achievements, nil
			},
		},
		nil,
		&stdout,
		&stderr,
	)

	if exitCode != ExitSuccess {
		t.Fatalf("Exit code = %d, want %d; stderr=%q", exitCode, ExitSuccess, stderr.String())
	}
	if api.lastConfig.Cookie != "foo=bar; s_stoken=prompt-token" ||
		api.lastConfig.SimpleToken != "prompt-token" {
		t.Fatalf("lastConfig = %+v, want cookie and token from prompt", api.lastConfig)
	}
}

func TestRunWithOptionsPromptsForBaseURLWhenMissing(t *testing.T) {
	api := &fakeAPI{html: `<div class="achieves-dock-item" data-id="42">Helpful</div>`}
	var stdout, stderr strings.Builder

	exitCode := RunWithOptions(
		context.Background(),
		[]string{"--userId=1000001", "--cookie=cookie=value; s_stoken=token"},
		mapLookup(nil),
		api,
		InteractiveOptions{
			SelectBaseURL: func() (string, error) {
				return "https://example.com", nil
			},
			SelectAchievements: func(title string, achievements []parser.Achievement) ([]parser.Achievement, error) {
				return achievements, nil
			},
		},
		nil,
		&stdout,
		&stderr,
	)

	if exitCode != ExitSuccess {
		t.Fatalf("Exit code = %d, want %d; stderr=%q", exitCode, ExitSuccess, stderr.String())
	}
	if api.lastConfig.BaseURL != "https://example.com" {
		t.Fatalf("lastConfig.BaseURL = %q, want base URL from prompt", api.lastConfig.BaseURL)
	}
}

type fakeAPI struct {
	html       string
	loadCalls  int
	lastConfig config.Config
}

func (f *fakeAPI) LoadAchievements(_ context.Context, cfg config.Config) (portalapi.AchievementsResponse, error) {
	f.loadCalls++
	f.lastConfig = cfg
	return portalapi.AchievementsResponse{
		HTML:   f.html,
		Status: true,
		Title:  "Reward Test User",
	}, nil
}

func (f *fakeAPI) SendAchievement(_ context.Context, cfg config.Config, achievementID int) (portalapi.SendResult, error) {
	f.lastConfig = cfg
	return portalapi.SendResult{
		StatusCode: http.StatusOK,
		Status:     true,
		Title:      "OK",
		RawBody:    []byte(`{"status":true,"title":"OK"}`),
	}, nil
}

func (f *fakeAPI) SearchEmployees(context.Context, config.Config, string) ([]portalapi.Employee, error) {
	return nil, nil
}

func mapLookup(values map[string]string) func(string) (string, bool) {
	return func(key string) (string, bool) {
		value, ok := values[key]
		return value, ok
	}
}

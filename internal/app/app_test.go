package app

import (
	"context"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kontsevoye/achivator/internal/config"
	"github.com/kontsevoye/achivator/internal/parser"
	"github.com/kontsevoye/achivator/internal/portalapi"
)

func TestRunSendsAchievementsWithAtMostFiveConcurrentRequests(t *testing.T) {
	api := &fakeAPI{
		html: `<div class="achieves-dock-item" data-id="1"></div>
			<div class="achieves-dock-item" data-id="2"></div>
			<div class="achieves-dock-item" data-id="3"></div>
			<div class="achieves-dock-item" data-id="4"></div>
			<div class="achieves-dock-item" data-id="5"></div>
			<div class="achieves-dock-item" data-id="6"></div>
			<div class="achieves-dock-item" data-id="7"></div>`,
		delay: 20 * time.Millisecond,
	}
	var stdout, stderr strings.Builder

	cfg := testAppConfig()
	cfg.NoInteraction = true

	exitCode := Run(context.Background(), api, cfg, nil, &stdout, &stderr)
	if exitCode != ExitSuccess {
		t.Fatalf("Exit code = %d, want %d; stderr=%q", exitCode, ExitSuccess, stderr.String())
	}
	if api.maxActive > 5 {
		t.Fatalf("max active sends = %d, want <= 5", api.maxActive)
	}
	if len(api.sentIDs) != 7 {
		t.Fatalf("sent IDs = %v, want 7 sends", api.sentIDs)
	}
	if !strings.Contains(stdout.String(), "Achievement #1 sent") ||
		!strings.Contains(stdout.String(), "Achievement #7 sent") {
		t.Fatalf("stdout = %q, want success lines", stdout.String())
	}
}

func TestRunReturnsFailureWhenNoAchievementsAvailable(t *testing.T) {
	api := &fakeAPI{html: `<div class="ignored" data-id="42"></div>`}
	var stdout, stderr strings.Builder

	cfg := testAppConfig()
	cfg.NoInteraction = true

	exitCode := Run(context.Background(), api, cfg, nil, &stdout, &stderr)
	if exitCode != ExitFailure {
		t.Fatalf("Exit code = %d, want %d", exitCode, ExitFailure)
	}
	if !strings.Contains(stderr.String(), "No achievements available.") {
		t.Fatalf("stderr = %q, want no achievements warning", stderr.String())
	}
	if len(api.sentIDs) != 0 {
		t.Fatalf("sent IDs = %v, want no sends", api.sentIDs)
	}
}

func TestRunReturnsFailureAfterFailedAchievementResponse(t *testing.T) {
	api := &fakeAPI{
		html:     `<div class="achieves-dock-item" data-id="42"></div>`,
		failID:   42,
		failBody: `{"status":false,"title":"Nope"}`,
	}
	var stdout, stderr strings.Builder

	cfg := testAppConfig()
	cfg.NoInteraction = true

	exitCode := Run(context.Background(), api, cfg, nil, &stdout, &stderr)
	if exitCode != ExitFailure {
		t.Fatalf("Exit code = %d, want %d", exitCode, ExitFailure)
	}
	for _, want := range []string{"Nope", "Status code: 200", `{"status":false,"title":"Nope"}`} {
		if !strings.Contains(stderr.String(), want) {
			t.Fatalf("stderr = %q, want failure message containing %q", stderr.String(), want)
		}
	}
}

func TestRunWithOptionsSendsOnlySelectedAchievements(t *testing.T) {
	api := &fakeAPI{
		html: `<div class="achieves-dock-item" data-id="42">Helpful</div>
			<div class="achieves-dock-item" data-id="77">Fast</div>`,
	}
	var stdout, stderr strings.Builder

	cfg := testAppConfig()

	exitCode := RunWithOptions(
		context.Background(),
		api,
		cfg,
		RunOptions{
			SelectAchievements: func(title string, achievements []parser.Achievement) ([]parser.Achievement, error) {
				if title != "Reward Test User" {
					t.Fatalf("Title = %q, want Reward Test User", title)
				}
				if len(achievements) != 2 || achievements[0].Name != "Helpful" || achievements[1].Name != "Fast" {
					t.Fatalf("Achievements = %#v, want parsed achievement names", achievements)
				}
				return []parser.Achievement{achievements[1]}, nil
			},
		},
		nil,
		&stdout,
		&stderr,
	)
	if exitCode != ExitSuccess {
		t.Fatalf("Exit code = %d, want %d; stderr=%q", exitCode, ExitSuccess, stderr.String())
	}
	if !reflect.DeepEqual(api.sentIDs, []int{77}) {
		t.Fatalf("sent IDs = %v, want only selected achievement", api.sentIDs)
	}
	if strings.Contains(stdout.String(), "Achievement #42 sent") ||
		!strings.Contains(stdout.String(), "Achievement #77 sent") {
		t.Fatalf("stdout = %q, want only selected achievement success", stdout.String())
	}
}

func TestRunWithOptionsUsesInteractiveSenderWithoutLegacySuccessLines(t *testing.T) {
	api := &fakeAPI{
		html: `<div class="achieves-dock-item" data-id="42">Helpful</div>
			<div class="achieves-dock-item" data-id="77">Fast</div>`,
	}
	var stdout, stderr strings.Builder
	var senderCalled bool

	cfg := testAppConfig()

	exitCode := RunWithOptions(
		context.Background(),
		api,
		cfg,
		RunOptions{
			SelectAchievements: func(string, []parser.Achievement) ([]parser.Achievement, error) {
				return []parser.Achievement{{ID: 77, Name: "Fast"}}, nil
			},
			SendAchievements: func(
				ctx context.Context,
				cfg config.Config,
				achievements []parser.Achievement,
				send SendAchievementFunc,
			) ([]AchievementSendResult, error) {
				senderCalled = true
				if len(achievements) != 1 || achievements[0].ID != 77 {
					t.Fatalf("achievements = %#v, want selected achievement", achievements)
				}
				response, err := send(ctx, cfg, achievements[0].ID)
				return []AchievementSendResult{{
					Achievement: achievements[0],
					Response:    response,
					Err:         err,
				}}, nil
			},
		},
		nil,
		&stdout,
		&stderr,
	)
	if exitCode != ExitSuccess {
		t.Fatalf("Exit code = %d, want %d; stderr=%q", exitCode, ExitSuccess, stderr.String())
	}
	if !senderCalled {
		t.Fatal("interactive sender was not called")
	}
	if stdout.String() != "" {
		t.Fatalf("stdout = %q, want no legacy success lines for interactive sender", stdout.String())
	}
	if !reflect.DeepEqual(api.sentIDs, []int{77}) {
		t.Fatalf("sent IDs = %v, want selected achievement sent by hook", api.sentIDs)
	}
}

func TestRunAsksConfirmationWithRecipientAndAchievementCount(t *testing.T) {
	api := &fakeAPI{
		html: `<div class="achieves-dock-item" data-id="42"></div>
			<div class="achieves-dock-item" data-id="77"></div>`,
	}
	var stdout, stderr strings.Builder

	exitCode := Run(context.Background(), api, testAppConfig(), strings.NewReader("y\n"), &stdout, &stderr)
	if exitCode != ExitSuccess {
		t.Fatalf("Exit code = %d, want %d; stderr=%q", exitCode, ExitSuccess, stderr.String())
	}
	if !strings.Contains(stdout.String(), "Reward Test User") ||
		!strings.Contains(stdout.String(), "2 achievements available") ||
		!strings.Contains(stdout.String(), "Send them all? [y/N]:") {
		t.Fatalf("stdout = %q, want recipient/count confirmation", stdout.String())
	}
	if len(api.sentIDs) != 2 {
		t.Fatalf("sent IDs = %v, want 2 sends", api.sentIDs)
	}
}

func TestRunCancelsWhenConfirmationRejected(t *testing.T) {
	api := &fakeAPI{html: `<div class="achieves-dock-item" data-id="42"></div>`}
	var stdout, stderr strings.Builder

	exitCode := Run(context.Background(), api, testAppConfig(), strings.NewReader("n\n"), &stdout, &stderr)
	if exitCode != ExitFailure {
		t.Fatalf("Exit code = %d, want %d", exitCode, ExitFailure)
	}
	if !strings.Contains(stderr.String(), "Operation cancelled.") {
		t.Fatalf("stderr = %q, want cancellation warning", stderr.String())
	}
	if len(api.sentIDs) != 0 {
		t.Fatalf("sent IDs = %v, want no sends", api.sentIDs)
	}
}

type fakeAPI struct {
	html     string
	delay    time.Duration
	failID   int
	failBody string

	mu        sync.Mutex
	active    int
	maxActive int
	sentIDs   []int
}

func (f *fakeAPI) LoadAchievements(context.Context, config.Config) (portalapi.AchievementsResponse, error) {
	return portalapi.AchievementsResponse{
		HTML:   f.html,
		Status: true,
		Title:  "Reward Test User",
	}, nil
}

func (f *fakeAPI) SendAchievement(_ context.Context, _ config.Config, achievementID int) (portalapi.SendResult, error) {
	f.mu.Lock()
	f.active++
	if f.active > f.maxActive {
		f.maxActive = f.active
	}
	f.sentIDs = append(f.sentIDs, achievementID)
	f.mu.Unlock()

	if f.delay > 0 {
		time.Sleep(f.delay)
	}

	f.mu.Lock()
	f.active--
	f.mu.Unlock()

	if achievementID == f.failID {
		return portalapi.SendResult{
			StatusCode: http.StatusOK,
			Status:     false,
			Title:      "Nope",
			RawBody:    []byte(f.failBody),
		}, nil
	}

	return portalapi.SendResult{
		StatusCode: http.StatusOK,
		Status:     true,
		Title:      "OK",
		RawBody:    []byte(fmt.Sprintf(`{"status":true,"title":"OK","id":%d}`, achievementID)),
	}, nil
}

func testAppConfig() config.Config {
	return config.Config{
		UserID:      1000001,
		SimpleToken: "token",
		Cookie:      "cookie=value",
	}
}

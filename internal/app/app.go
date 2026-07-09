package app

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/kontsevoye/achivator/internal/config"
	"github.com/kontsevoye/achivator/internal/parser"
	"github.com/kontsevoye/achivator/internal/portalapi"
)

const (
	ExitSuccess = 0
	ExitFailure = 1

	sendWorkerCount = 5
)

type API interface {
	LoadAchievements(context.Context, config.Config) (portalapi.AchievementsResponse, error)
	SendAchievement(context.Context, config.Config, int) (portalapi.SendResult, error)
}

type AchievementSelector func(title string, achievements []parser.Achievement) ([]parser.Achievement, error)
type SendAchievementFunc func(context.Context, config.Config, int) (portalapi.SendResult, error)
type AchievementSender func(context.Context, config.Config, []parser.Achievement, SendAchievementFunc) ([]AchievementSendResult, error)

type AchievementSendResult struct {
	Achievement parser.Achievement
	Response    portalapi.SendResult
	Err         error
}

type RunOptions struct {
	SelectAchievements AchievementSelector
	SendAchievements   AchievementSender
}

func Run(ctx context.Context, api API, cfg config.Config, stdin io.Reader, stdout io.Writer, stderr io.Writer) int {
	return RunWithOptions(ctx, api, cfg, RunOptions{}, stdin, stdout, stderr)
}

func RunWithOptions(
	ctx context.Context,
	api API,
	cfg config.Config,
	options RunOptions,
	stdin io.Reader,
	stdout io.Writer,
	stderr io.Writer,
) int {
	if stdin == nil {
		stdin = strings.NewReader("")
	}
	if stdout == nil {
		stdout = io.Discard
	}
	if stderr == nil {
		stderr = io.Discard
	}

	achievements, err := api.LoadAchievements(ctx, cfg)
	if err != nil {
		fmt.Fprintf(stderr, "Load achievements failed: %v\n", err)
		return ExitFailure
	}

	availableAchievements, err := parser.ExtractAchievements(achievements.HTML)
	if err != nil {
		fmt.Fprintf(stderr, "Parse achievements failed: %v\n", err)
		return ExitFailure
	}
	if len(availableAchievements) < 1 {
		fmt.Fprintln(stderr, "No achievements available.")
		return ExitFailure
	}
	selectedAchievements := availableAchievements
	if !cfg.NoInteraction {
		if options.SelectAchievements != nil {
			selectedAchievements, err = options.SelectAchievements(achievements.Title, availableAchievements)
			if err != nil {
				fmt.Fprintf(stderr, "Select achievements failed: %v\n", err)
				return ExitFailure
			}
		} else if !confirmSend(stdin, stdout, achievements.Title, len(availableAchievements)) {
			fmt.Fprintln(stderr, "Operation cancelled.")
			return ExitFailure
		}
	}
	if len(selectedAchievements) < 1 {
		fmt.Fprintln(stderr, "No achievements selected.")
		return ExitFailure
	}

	useInteractiveSender := !cfg.NoInteraction && options.SendAchievements != nil
	var sendResults []AchievementSendResult
	if useInteractiveSender {
		sendResults, err = options.SendAchievements(ctx, cfg, selectedAchievements, api.SendAchievement)
		if err != nil {
			fmt.Fprintf(stderr, "Send achievements failed: %v\n", err)
			return ExitFailure
		}
	} else {
		sendResults = sendSelectedAchievements(ctx, api, cfg, selectedAchievements)
	}

	for _, result := range sendResults {
		if result.Err != nil {
			fmt.Fprintf(stderr, "Send achievement #%d failed: %v\n", result.Achievement.ID, result.Err)
			return ExitFailure
		}
		if result.Response.StatusCode != http.StatusOK || !result.Response.Status {
			fmt.Fprintf(
				stderr,
				"Achievement send failed: %s. Status code: %d. Content: %s\n",
				result.Response.Title,
				result.Response.StatusCode,
				string(result.Response.RawBody),
			)
			return ExitFailure
		}

		if !useInteractiveSender {
			fmt.Fprintf(stdout, "Achievement #%d sent\n", result.Achievement.ID)
		}
	}

	return ExitSuccess
}

func sendSelectedAchievements(ctx context.Context, api API, cfg config.Config, achievements []parser.Achievement) []AchievementSendResult {
	achievementIDs := make([]int, 0, len(achievements))
	achievementByID := make(map[int]parser.Achievement, len(achievements))
	for _, achievement := range achievements {
		achievementIDs = append(achievementIDs, achievement.ID)
		achievementByID[achievement.ID] = achievement
	}

	results := sendAchievements(ctx, api, cfg, achievementIDs)
	sendResults := make([]AchievementSendResult, 0, len(results))
	for index, achievementID := range achievementIDs {
		result := results[index]
		sendResults = append(sendResults, AchievementSendResult{
			Achievement: achievementByID[achievementID],
			Response:    result.response,
			Err:         result.err,
		})
	}

	return sendResults
}

func confirmSend(stdin io.Reader, stdout io.Writer, recipient string, achievementCount int) bool {
	fmt.Fprintln(stdout, recipient)
	fmt.Fprintf(stdout, "%d achievements available. Send them all? [y/N]: ", achievementCount)

	scanner := bufio.NewScanner(stdin)
	if !scanner.Scan() {
		return false
	}

	answer := strings.ToLower(strings.TrimSpace(scanner.Text()))
	return answer == "y" || answer == "yes"
}

type sendResult struct {
	response portalapi.SendResult
	err      error
}

type sendJob struct {
	index         int
	achievementID int
}

func sendAchievements(ctx context.Context, api API, cfg config.Config, achievementIDs []int) []sendResult {
	results := make([]sendResult, len(achievementIDs))
	jobs := make(chan sendJob)
	done := make(chan struct{})

	workerCount := sendWorkerCount
	if len(achievementIDs) < workerCount {
		workerCount = len(achievementIDs)
	}

	for range workerCount {
		go func() {
			for job := range jobs {
				response, err := api.SendAchievement(ctx, cfg, job.achievementID)
				results[job.index] = sendResult{response: response, err: err}
			}
			done <- struct{}{}
		}()
	}

	for index, achievementID := range achievementIDs {
		jobs <- sendJob{index: index, achievementID: achievementID}
	}
	close(jobs)

	for range workerCount {
		<-done
	}

	return results
}

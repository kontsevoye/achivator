package cli

import (
	"context"
	"fmt"
	"io"

	"github.com/kontsevoye/achivator/internal/app"
	"github.com/kontsevoye/achivator/internal/config"
	"github.com/kontsevoye/achivator/internal/portalapi"
)

const (
	ExitSuccess = app.ExitSuccess
	ExitFailure = app.ExitFailure
	ExitUsage   = 2
)

type API interface {
	app.API
	EmployeeSearcher
}

type EmployeeSearcher interface {
	SearchEmployees(context.Context, config.Config, string) ([]portalapi.Employee, error)
}

type EmployeeSelector func(context.Context, config.Config, EmployeeSearcher) (portalapi.Employee, error)
type CookieSelector func() (string, error)
type BaseURLSelector func() (string, error)

type InteractiveOptions struct {
	SelectBaseURL      BaseURLSelector
	SelectCookie       CookieSelector
	SelectEmployee     EmployeeSelector
	SelectAchievements app.AchievementSelector
	SendAchievements   app.AchievementSender
}

func Run(
	ctx context.Context,
	args []string,
	lookupEnv func(string) (string, bool),
	api API,
	stdin io.Reader,
	stdout io.Writer,
	stderr io.Writer,
) int {
	return RunWithOptions(ctx, args, lookupEnv, api, InteractiveOptions{}, stdin, stdout, stderr)
}

func RunWithOptions(
	ctx context.Context,
	args []string,
	lookupEnv func(string) (string, bool),
	api API,
	options InteractiveOptions,
	stdin io.Reader,
	stdout io.Writer,
	stderr io.Writer,
) int {
	if stdout == nil {
		stdout = io.Discard
	}
	if stderr == nil {
		stderr = io.Discard
	}

	cfg, help, err := config.Parse(args, lookupEnv)
	if help {
		WriteUsage(stdout)
		return ExitSuccess
	}
	if err != nil {
		WriteUsage(stdout)
		fmt.Fprintln(stderr, err)
		return ExitUsage
	}

	if cfg.BaseURL == "" {
		if options.SelectBaseURL == nil {
			WriteUsage(stdout)
			fmt.Fprintln(stderr, "baseURL is required when interactive base URL prompt is unavailable")
			return ExitUsage
		}
		baseURL, err := options.SelectBaseURL()
		if err != nil {
			fmt.Fprintf(stderr, "Read baseURL failed: %v\n", err)
			return ExitFailure
		}
		cfg, err = config.ApplyBaseURL(cfg, baseURL)
		if err != nil {
			fmt.Fprintf(stderr, "Read baseURL failed: %v\n", err)
			return ExitFailure
		}
	}

	if cfg.Cookie == "" {
		if options.SelectCookie == nil {
			WriteUsage(stdout)
			fmt.Fprintln(stderr, "cookie is required when interactive cookie prompt is unavailable")
			return ExitUsage
		}
		cookie, err := options.SelectCookie()
		if err != nil {
			fmt.Fprintf(stderr, "Read cookie failed: %v\n", err)
			return ExitFailure
		}
		cfg, err = config.ApplyCookie(cfg, cookie)
		if err != nil {
			fmt.Fprintf(stderr, "Read cookie failed: %v\n", err)
			return ExitFailure
		}
	}

	if cfg.UserID == 0 {
		if cfg.NoInteraction {
			WriteUsage(stdout)
			fmt.Fprintln(stderr, "userId is required in --no-interaction mode")
			return ExitUsage
		}
		if options.SelectEmployee == nil {
			WriteUsage(stdout)
			fmt.Fprintln(stderr, "userId is required when interactive employee selector is unavailable")
			return ExitUsage
		}

		employee, err := options.SelectEmployee(ctx, cfg, api)
		if err != nil {
			fmt.Fprintf(stderr, "Select employee failed: %v\n", err)
			return ExitFailure
		}
		cfg.UserID = employee.ID
	}

	return app.RunWithOptions(ctx, api, cfg, app.RunOptions{
		SelectAchievements: options.SelectAchievements,
		SendAchievements:   options.SendAchievements,
	}, stdin, stdout, stderr)
}

func WriteUsage(output io.Writer) {
	fmt.Fprint(output, `Achivator lets you select achievements and send them to a selected employee.

Usage:
  achivator [--baseURL=https://example.com] [--userId=1000001] [--cookie="..."]

Options:
  -u, --userId string        User ID. Overrides ACHIVATOR_USER_ID. Optional in interactive mode.
  -s, --simpleToken string   X-Simple-Token header. Overrides ACHIVATOR_SIMPLE_TOKEN. Optional when cookie contains s_stoken.
  -c, --cookie string        Cookie header. Overrides ACHIVATOR_COOKIE. Optional in interactive mode.
  -b, --baseURL string       Portal base URL. Overrides ACHIVATOR_BASE_URL. Optional in interactive mode.
  -n, --no-interaction   Skip TUI screens and send all achievements. Requires baseURL, userId, and cookie.
  -h, --help             Show this help and exit.

Environment:
  ACHIVATOR_USER_ID        User ID.
  ACHIVATOR_SIMPLE_TOKEN   X-Simple-Token header. Optional when cookie contains s_stoken.
  ACHIVATOR_COOKIE         Cookie header.
  ACHIVATOR_BASE_URL       Portal base URL.
`)
}

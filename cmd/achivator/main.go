package main

import (
	"context"
	"os"

	"github.com/kontsevoye/achivator/internal/cli"
	"github.com/kontsevoye/achivator/internal/config"
	"github.com/kontsevoye/achivator/internal/portalapi"
	"github.com/kontsevoye/achivator/internal/tui"
)

func main() {
	client := portalapi.NewClient(portalapi.DefaultHTTPClient())

	os.Exit(cli.RunWithOptions(
		context.Background(),
		os.Args[1:],
		os.LookupEnv,
		client,
		cli.InteractiveOptions{
			SelectBaseURL: tui.SelectBaseURL,
			SelectCookie:  tui.SelectCookie,
			SelectEmployee: func(ctx context.Context, cfg config.Config, searcher cli.EmployeeSearcher) (portalapi.Employee, error) {
				return tui.SelectEmployee(ctx, cfg, searcher)
			},
			SelectAchievements: tui.SelectAchievements,
			SendAchievements:   tui.SendAchievements,
		},
		os.Stdin,
		os.Stdout,
		os.Stderr,
	))
}

package config

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

const (
	EnvUserID      = "ACHIVATOR_USER_ID"
	EnvSimpleToken = "ACHIVATOR_SIMPLE_TOKEN"
	EnvCookie      = "ACHIVATOR_COOKIE"
	EnvBaseURL     = "ACHIVATOR_BASE_URL"
)

type Config struct {
	UserID        int
	SimpleToken   string
	Cookie        string
	BaseURL       string
	NoInteraction bool
}

func Parse(args []string, lookupEnv func(string) (string, bool)) (Config, bool, error) {
	if hasHelp(args) {
		return Config{}, true, nil
	}
	if lookupEnv == nil {
		lookupEnv = func(string) (string, bool) { return "", false }
	}

	flags := flag.NewFlagSet("achivator", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	userID := flags.String("userId", envDefault(lookupEnv, EnvUserID), "User ID")
	simpleToken := flags.String("simpleToken", envDefault(lookupEnv, EnvSimpleToken), "X-Simple-Token header")
	cookie := flags.String("cookie", envDefault(lookupEnv, EnvCookie), "Cookie header")
	baseURL := flags.String("baseURL", envDefault(lookupEnv, EnvBaseURL), "Portal base URL")
	flags.StringVar(userID, "u", *userID, "User ID")
	flags.StringVar(simpleToken, "s", *simpleToken, "X-Simple-Token header")
	flags.StringVar(cookie, "c", *cookie, "Cookie header")
	flags.StringVar(baseURL, "b", *baseURL, "Portal base URL")
	noInteractionLong := flags.Bool("no-interaction", false, "Skip confirmation prompts")
	noInteractionShort := flags.Bool("n", false, "Skip confirmation prompts")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return Config{}, true, nil
		}
		return Config{}, false, err
	}
	if flags.NArg() > 0 {
		return Config{}, false, fmt.Errorf("unexpected arguments: %s", strings.Join(flags.Args(), " "))
	}

	var missing []string
	if *cookie != "" {
		applied, err := ApplyCookie(Config{SimpleToken: *simpleToken}, *cookie)
		if err != nil {
			missing = append(missing, err.Error())
		}
		*simpleToken = applied.SimpleToken
	} else if *noInteractionLong || *noInteractionShort {
		missing = append(missing, "cookie")
	}
	if *baseURL != "" {
		applied, err := ApplyBaseURL(Config{}, *baseURL)
		if err != nil {
			return Config{}, false, err
		}
		*baseURL = applied.BaseURL
	} else if *noInteractionLong || *noInteractionShort {
		missing = append(missing, "baseURL")
	}
	if len(missing) > 0 {
		return Config{}, false, fmt.Errorf("missing required option or env: %s", strings.Join(missing, ", "))
	}

	var parsedUserID int
	if *userID != "" {
		var err error
		parsedUserID, err = strconv.Atoi(*userID)
		if err != nil {
			return Config{}, false, fmt.Errorf("userId must be a number")
		}
		if parsedUserID < 1 {
			return Config{}, false, fmt.Errorf("userId must be greater than 0")
		}
	}

	return Config{
		UserID:        parsedUserID,
		SimpleToken:   *simpleToken,
		Cookie:        *cookie,
		BaseURL:       *baseURL,
		NoInteraction: *noInteractionLong || *noInteractionShort,
	}, false, nil
}

func envDefault(lookupEnv func(string) (string, bool), key string) string {
	value, ok := lookupEnv(key)
	if !ok {
		return ""
	}

	return value
}

func ApplyCookie(cfg Config, cookie string) (Config, error) {
	cfg.Cookie = cookie
	if cfg.SimpleToken == "" {
		cfg.SimpleToken = extractSimpleTokenFromCookie(cookie)
	}
	if cfg.SimpleToken == "" {
		return Config{}, fmt.Errorf("cookie must contain s_stoken, or pass --simpleToken as an override")
	}

	return cfg, nil
}

func ApplyBaseURL(cfg Config, baseURL string) (Config, error) {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	parsedBaseURL, err := url.Parse(baseURL)
	if err != nil {
		return Config{}, fmt.Errorf("parse baseURL: %w", err)
	}
	if parsedBaseURL.Scheme == "" || parsedBaseURL.Host == "" {
		return Config{}, fmt.Errorf("baseURL must include scheme and host")
	}

	cfg.BaseURL = baseURL
	return cfg, nil
}

func extractSimpleTokenFromCookie(cookie string) string {
	request := http.Request{
		Header: http.Header{"Cookie": []string{cookie}},
	}
	for _, parsedCookie := range request.Cookies() {
		if parsedCookie.Name == "s_stoken" {
			return parsedCookie.Value
		}
	}

	return ""
}

func hasHelp(args []string) bool {
	for _, arg := range args {
		if arg == "--help" || arg == "-help" || arg == "-h" {
			return true
		}
	}

	return false
}

package config

import (
	"strings"
	"testing"
)

func mapLookup(values map[string]string) func(string) (string, bool) {
	return func(key string) (string, bool) {
		value, ok := values[key]
		return value, ok
	}
}

func TestParseMergesOptionsAndEnvironment(t *testing.T) {
	cfg, help, err := Parse(
		nil,
		mapLookup(map[string]string{
			"ACHIVATOR_USER_ID":  "1000001",
			"ACHIVATOR_COOKIE":   "cookie=value; s_stoken=env-cookie-token",
			"ACHIVATOR_BASE_URL": "https://example.com",
		}),
	)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	if help {
		t.Fatal("Parse returned help=true")
	}

	if cfg.UserID != 1000001 {
		t.Fatalf("UserID = %d, want 1000001", cfg.UserID)
	}
	if cfg.SimpleToken != "env-cookie-token" {
		t.Fatalf("SimpleToken = %q, want env-cookie-token", cfg.SimpleToken)
	}
	if cfg.Cookie != "cookie=value; s_stoken=env-cookie-token" {
		t.Fatalf("Cookie = %q, want original cookie", cfg.Cookie)
	}
	if cfg.BaseURL != "https://example.com" {
		t.Fatalf("BaseURL = %q, want env base URL", cfg.BaseURL)
	}
}

func TestParseOptionsOverrideEnvironment(t *testing.T) {
	cfg, help, err := Parse(
		[]string{"--userId=1000001", "--simpleToken=option-token", "--cookie=option-cookie", "--baseURL=https://example.com/option"},
		mapLookup(map[string]string{
			"ACHIVATOR_USER_ID":      "1",
			"ACHIVATOR_SIMPLE_TOKEN": "env-token",
			"ACHIVATOR_COOKIE":       "env-cookie",
			"ACHIVATOR_BASE_URL":     "https://example.com/env",
		}),
	)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	if help {
		t.Fatal("Parse returned help=true")
	}

	if cfg.UserID != 1000001 || cfg.SimpleToken != "option-token" || cfg.Cookie != "option-cookie" ||
		cfg.BaseURL != "https://example.com/option" {
		t.Fatalf("Config = %+v, want option values", cfg)
	}
}

func TestParseRequiresValidBaseURL(t *testing.T) {
	_, help, err := Parse(
		[]string{"--baseURL=not-a-url"},
		mapLookup(nil),
	)
	if err == nil {
		t.Fatal("Parse returned nil error")
	}
	if help {
		t.Fatal("Parse returned help=true")
	}
	if !strings.Contains(err.Error(), "baseURL must include scheme and host") {
		t.Fatalf("Error = %q, want baseURL validation", err)
	}
}

func TestParseExplicitSimpleTokenOverridesCookieToken(t *testing.T) {
	cfg, help, err := Parse(
		[]string{
			"--userId=1000001",
			"--simpleToken=option-token",
			"--cookie=cookie=value; s_stoken=cookie-token",
		},
		mapLookup(nil),
	)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	if help {
		t.Fatal("Parse returned help=true")
	}

	if cfg.SimpleToken != "option-token" {
		t.Fatalf("SimpleToken = %q, want explicit option token", cfg.SimpleToken)
	}
}

func TestParseAllowsMissingUserIDForInteractiveSelection(t *testing.T) {
	cfg, help, err := Parse(
		[]string{"--cookie=cookie=value; s_stoken=cookie-token"},
		mapLookup(nil),
	)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	if help {
		t.Fatal("Parse returned help=true")
	}
	if cfg.UserID != 0 {
		t.Fatalf("UserID = %d, want zero value for interactive selection", cfg.UserID)
	}
	if cfg.SimpleToken != "cookie-token" {
		t.Fatalf("SimpleToken = %q, want token from cookie", cfg.SimpleToken)
	}
}

func TestParseRequiresSimpleTokenWhenCookieHasNoStoken(t *testing.T) {
	_, help, err := Parse(
		[]string{"--userId=1000001", "--cookie=cookie=value"},
		mapLookup(nil),
	)
	if err == nil {
		t.Fatal("Parse returned nil error")
	}
	if help {
		t.Fatal("Parse returned help=true")
	}
	if !strings.Contains(err.Error(), "cookie must contain s_stoken") ||
		!strings.Contains(err.Error(), "pass --simpleToken as an override") {
		t.Fatalf("Error = %q, want actionable s_stoken/simpleToken guidance", err)
	}
}

func TestParseAllowsMissingCookieForInteractivePrompt(t *testing.T) {
	cfg, help, err := Parse(nil, mapLookup(nil))
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	if help {
		t.Fatal("Parse returned help=true")
	}
	if cfg.Cookie != "" || cfg.SimpleToken != "" {
		t.Fatalf("Config = %+v, want missing cookie and token for interactive prompt", cfg)
	}
}

func TestParseRequiresCookieInNoInteractionMode(t *testing.T) {
	_, help, err := Parse([]string{"--userId=1000001", "--baseURL=https://example.com", "-n"}, mapLookup(nil))
	if err == nil {
		t.Fatal("Parse returned nil error")
	}
	if help {
		t.Fatal("Parse returned help=true")
	}
	if !strings.Contains(err.Error(), "cookie") {
		t.Fatalf("Error = %q, want mention of cookie", err)
	}
}

func TestParseRequiresBaseURLInNoInteractionMode(t *testing.T) {
	_, help, err := Parse(
		[]string{"--userId=1000001", "--cookie=cookie=value; s_stoken=token", "-n"},
		mapLookup(nil),
	)
	if err == nil {
		t.Fatal("Parse returned nil error")
	}
	if help {
		t.Fatal("Parse returned help=true")
	}
	if !strings.Contains(err.Error(), "baseURL") {
		t.Fatalf("Error = %q, want mention of baseURL", err)
	}
}

func TestApplyCookieExtractsSimpleToken(t *testing.T) {
	cfg, err := ApplyCookie(Config{}, "foo=bar; s_stoken=cookie-token")
	if err != nil {
		t.Fatalf("ApplyCookie returned error: %v", err)
	}
	if cfg.Cookie != "foo=bar; s_stoken=cookie-token" {
		t.Fatalf("Cookie = %q, want original cookie", cfg.Cookie)
	}
	if cfg.SimpleToken != "cookie-token" {
		t.Fatalf("SimpleToken = %q, want token from cookie", cfg.SimpleToken)
	}
}

func TestApplyCookieKeepsExplicitSimpleToken(t *testing.T) {
	cfg, err := ApplyCookie(Config{SimpleToken: "option-token"}, "foo=bar; s_stoken=cookie-token")
	if err != nil {
		t.Fatalf("ApplyCookie returned error: %v", err)
	}
	if cfg.SimpleToken != "option-token" {
		t.Fatalf("SimpleToken = %q, want explicit token preserved", cfg.SimpleToken)
	}
}

func TestApplyCookieRejectsCookieWithoutStokenWhenTokenMissing(t *testing.T) {
	_, err := ApplyCookie(Config{}, "foo=bar")
	if err == nil {
		t.Fatal("ApplyCookie returned nil error")
	}
	if !strings.Contains(err.Error(), "cookie must contain s_stoken") {
		t.Fatalf("Error = %q, want s_stoken guidance", err)
	}
}

func TestParseShortAliasesForRequiredOptions(t *testing.T) {
	cfg, help, err := Parse(
		[]string{"-u=1000001", "-s=option-token", "-c=option-cookie", "-b=https://example.com"},
		mapLookup(nil),
	)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	if help {
		t.Fatal("Parse returned help=true")
	}

	if cfg.UserID != 1000001 || cfg.SimpleToken != "option-token" || cfg.Cookie != "option-cookie" ||
		cfg.BaseURL != "https://example.com" {
		t.Fatalf("Config = %+v, want short alias values", cfg)
	}
}

func TestParseEmptyUserIDOptionOverridesEnvironmentAndEnablesInteractiveSelection(t *testing.T) {
	cfg, help, err := Parse(
		[]string{"--userId=", "--simpleToken=option-token", "--cookie=option-cookie"},
		mapLookup(map[string]string{
			"ACHIVATOR_USER_ID": "1000001",
		}),
	)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	if help {
		t.Fatal("Parse returned help=true")
	}
	if cfg.UserID != 0 {
		t.Fatalf("UserID = %d, want zero value for interactive selection", cfg.UserID)
	}
}

func TestParseHelpWinsOverCompleteConfiguration(t *testing.T) {
	_, help, err := Parse(
		[]string{"--userId=1000001", "--simpleToken=option-token", "--cookie=option-cookie", "--help"},
		mapLookup(nil),
	)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	if !help {
		t.Fatal("Parse returned help=false")
	}
}

func TestParseNoInteractionOptions(t *testing.T) {
	for _, args := range [][]string{
		{"--no-interaction"},
		{"-n"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			cfg, help, err := Parse(
				append(args, "--userId=1000001", "--simpleToken=option-token", "--cookie=option-cookie", "--baseURL=https://example.com"),
				mapLookup(nil),
			)
			if err != nil {
				t.Fatalf("Parse returned error: %v", err)
			}
			if help {
				t.Fatal("Parse returned help=true")
			}
			if !cfg.NoInteraction {
				t.Fatalf("NoInteraction = false, want true for args %v", args)
			}
		})
	}
}

func TestParseMissingValuesAllowedForInteractivePrompts(t *testing.T) {
	cfg, help, err := Parse([]string{}, mapLookup(nil))
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	if help {
		t.Fatal("Parse returned help=true")
	}
	if cfg.UserID != 0 || cfg.Cookie != "" || cfg.SimpleToken != "" || cfg.BaseURL != "" {
		t.Fatalf("Config = %+v, want empty interactive config", cfg)
	}
}

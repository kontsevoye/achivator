# Achivator Go

Small Go CLI for sending all currently available achievements to a selected
employee through a configurable employee portal.

The command reads optional `baseURL`, optional `cookie`, optional `userId`, and
optional `simpleToken` from flags or environment variables. When `baseURL` or
`cookie` is omitted in interactive mode, the Bubble Tea TUI prompts for the
portal base URL and full Cookie header, validating that the cookie contains
`s_stoken`. When `simpleToken` is not passed explicitly, it is derived from the
`s_stoken` cookie value. When `userId` is omitted in interactive mode, the
Bubble Tea TUI searches employees through the portal. The app then loads
available achievements, lets the user choose a subset in a Bubble Tea list with
counters and final confirmation, and sends selected achievements through a
Bubble Tea progress screen with a live log. `--no-interaction`/`-n` requires
`baseURL`, `userId`, and `cookie`, then sends all available achievements with
plain stdout output.

## Development Notes

- Keep changes narrow and preserve the existing package layout:
  `cmd/achivator`, `internal/cli`, `internal/config`, `internal/app`,
  `internal/portalapi`, `internal/parser`, and `internal/tui`.
- Use ready Bubble Tea/Bubbles components for terminal UI behavior; do not
  hand-roll terminal input, list navigation, or text widgets.
- Prefer tests close to the changed package.
- After changes, the code must fully pass formatting, tests, and static checks
  before the task is reported complete:

```bash
GOCACHE=/private/tmp/achivator-go-build-cache go fmt ./...
GOCACHE=/private/tmp/achivator-go-build-cache go test ./...
GOCACHE=/private/tmp/achivator-go-build-cache go vet ./...
```

- If Nix files or packaging behavior are changed, also run the relevant Nix
  checks, such as `nix fmt` and `nix build .#achivator`.
- Run Go commands with an explicit cache under `/private/tmp` to avoid sandbox
  failures from the default cache under the home directory:

```bash
GOCACHE=/private/tmp/achivator-go-build-cache go test ./...
GOCACHE=/private/tmp/achivator-go-build-cache go run ./cmd/achivator --baseURL=https://example.com --userId=1000001 --cookie="...; s_stoken=..."
```

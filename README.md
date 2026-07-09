# Achivator

Interactive CLI for sending available achievements to a selected employee
through a configurable employee portal.

## Run With Nix

The default mode is interactive. It asks for the portal URL, full Cookie header,
employee search query, achievement selection, and final confirmation in the
terminal UI.

```bash
nix run github:kontsevoye/achivator
```

## Run With Docker

The published image lives in GHCR under the same repository name:

```bash
docker run --rm -it ghcr.io/kontsevoye/achivator:latest
```

## What You Need

During the interactive run, paste:

- Portal base URL, for example `https://example.com`
- Full Cookie header from your browser session

The cookie must include `s_stoken`, `s_company_id`, and `s_session`. If `userId`
is not provided, Achivator opens an employee search screen.

## Non-Interactive Mode

For scripts, pass the required values explicitly:

```bash
nix run github:kontsevoye/achivator -- \
  --baseURL=https://example.com \
  --userId=1000001 \
  --cookie="s_company_id=1; s_session=...; s_stoken=..." \
  --no-interaction
```

The same options work with Docker:

```bash
docker run --rm ghcr.io/kontsevoye/achivator:latest \
  --baseURL=https://example.com \
  --userId=1000001 \
  --cookie="s_company_id=1; s_session=...; s_stoken=..." \
  --no-interaction
```

Environment variables are also supported:

```bash
ACHIVATOR_BASE_URL=https://example.com \
ACHIVATOR_USER_ID=1000001 \
ACHIVATOR_COOKIE="s_company_id=1; s_session=...; s_stoken=..." \
nix run github:kontsevoye/achivator -- --no-interaction
```

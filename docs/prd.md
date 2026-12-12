# PRD: nino-cli

## 1. Overview

nino-cli is a command-line tool that stores and displays environment variables for Neon, Firebase, Gemini, and Discord. It also inspects a Neon database (schemas, tables, one-to-many relationships).

## 2. Goals

- Give developers one simple CLI to manage service credentials locally.
- Keep secrets in a local config file and a `.env` file, never in source control.
- Allow quick inspection of a Neon database structure.

## 3. Non-Goals

- No cloud sync of credentials.
- No multi-user or team features.
- No GUI.

## 4. Target Users

Developers who use Neon, Firebase, Gemini, and Discord and want a quick way to set and read their credentials from the terminal.

## 5. Features

### 5.1 Set and show environment variables

- `nino-cli` (no args) prints all stored values.
- `nino-cli set [service value]...` sets one or more values.
- `nino-cli show [service]` prints one or all values.
- `nino-cli env` manages environment variables interactively.

### 5.2 Backup and restore

- `nino-cli backup [file]` exports the config to a JSON file.
- `nino-cli restore [file]` imports the config from a JSON file.

### 5.3 Neon inspection

- `nino-cli neon [value]` sets or shows the Neon database URL.
- `nino-cli neon schema` lists schemas.
- `nino-cli neon tables [schema]` lists tables.
- `nino-cli neon onetomany [schema]` lists foreign-key (one-to-many) relationships.

### 5.4 Other services

- `nino-cli firebase`, `nino-cli gemini`, `nino-cli discord` set or show each service's value.

## 6. Configuration

- Config file: `.nino-cli.json` in the current directory, or `~/.nino-cli/config.json`.
- Override path with `NINO_CLI_CONFIG` environment variable.
- `.env` is kept in sync with the stored values.

## 7. Success Metrics

- A developer can set all four credentials in under one minute.
- `go build ./...` passes with no errors.

## 8. Risks

- Secrets may leak if config files are committed; mitigated by `.gitignore`.
- Neon connection requires network access.

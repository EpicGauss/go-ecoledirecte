# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
# Build the library
go build ./...

# Build the CLI binary
go build -o ed ./cmd/ed

# Vet
go vet ./...

# Run a single test
go test ./... -run TestName
```

## Architecture

The repo is split into two layers:

**Root package `ecoledirecte`** — reusable client library (no `main`):
- `client.go` — `Client` struct, `New(username, password)` constructor, HTTP transport, auth (login + MFA via QCM), `LoadEnv`/`ConfigFile` helpers. Auth state (`token`, `gtk`, `cn`/`cv`) is kept on the struct and updated transparently per request.
- `account.go` — `Student` type, `Students()` method, `parseLoginResponse()` which populates students from the login JSON (handles both parent accounts with `profile.eleves` and direct student accounts with `typeCompte == "E"`).
- `homework.go`, `timetable.go`, `grades.go`, `messages.go` — one public method each (`GetHomeworks`, `GetLessons`, `GetGrades`, `GetMessages`), returning typed slices. Raw `map[string]any` API responses are mapped to structs inside these files.

**`cmd/ed/`** — cobra CLI, one file per subcommand:
- `main.go` — root command, `PersistentPreRunE` (handles auth for every subcommand), shared `client` var, `resolveEleve()`/`anneeScolaireFor()` helpers, `AddCommand`.
- One file per subcommand: `devoirs.go`, `emploidutemps.go`, `notes.go`, `eleves.go`, `messages.go`. Each declares its `var xxxCmd` and a local `init()` only if it needs flags.

## Key conventions

**MFA (QCM):** The API requires answering a security question on first login from a new device. Answers are stored in `qcm.json` (checked in `./` first, then `~/.ecoledirecte/`). When an unknown question is encountered, all choices are saved to that file and a `*MFAError` is returned — the user edits the file to keep only the correct answer and retries.

**eleveID:** Not stored on the client. Passed explicitly to each API method. `resolveEleve()` in the CLI auto-detects it from `client.Students()` (populated at login); `--eleve` overrides.

**`GetMessages` routing:** Takes both `familyID` and `eleveID`; pass one and leave the other empty. Uses `/familles/{id}/messages.awp` or `/eleves/{id}/messages.awp` accordingly.

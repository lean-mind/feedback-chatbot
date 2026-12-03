# Dev experience: land in the project and run it in one command

Objective: make it quick to start working on the project, on macOS, Linux and Windows. Branch: `feat/dev-experience` · Delivery: ask-on-risk · Runners: `go test ./...` (server/), `npm test` (widget/).

## Specs

- S1 User (verbatim): "Vamos a mejorar la dev experiencie de este proyecto, es algo tedioso de aterrizar en el, qué cosas se te ocurren ?" and, about the tooling: "si hay gente q usan windows".
- S2 One command starts everything (`npm run dev` from the repo root): the server and the widget demo, free ports, development defaults, the URLs printed, and everything stops with Ctrl+C. No bash, no make: it must work on Windows (so the orchestrator is a Go program and the entry point a root `package.json`).
- S3 A `.env` at the root (git-ignored, with a committed `.env.example`) is read by that command; variables already in the environment win. The server itself keeps reading only the environment (standard library only).
- S4 Without `LLM_API_KEY` the command starts a built-in fake model, so the chat and the dashboard can be tried with no account and no cost. The fake answers in the real JSON formats and keeps what the student said.
- S5 `npm run check` runs the checks of the CI locally (`go vet`, `go test`, widget format, types and tests); `npm run check:race` adds the race detector, which needs a C compiler on Windows.
- S6 Configuration errors are listed all at once, not one per run.
- S7 Versions are aligned: Go (go.mod = Dockerfile = CI) and Node (24, `.nvmrc` and `engines`).
- S8 A short "start here" guide (README top and `CONTRIBUTING.md`) and an `AGENTS.md` at the root for agents; Windows notes (line endings, symlinks of the skills, race detector).
- S9 (assumption) Sample data (`seed`) comes in a second change; Docker Compose, hot reload and pre-commit hooks stay out.

## Tasks

| ID  | Specs  | Route  | Status                                                                                   | Evidence                                                                                    |
| --- | ------ | ------ | ---------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------- |
| T1  | S3, S4 | inline | done                                                                                     | 41b5c06 (devenv + fakellm tests green)                                                      |
| T2  | S2, S3 | inline | done                                                                                     | 41b5c06; real run: server+Vite up, 3-turn chat through the proxy stored a report            |
| T3  | S6     | inline | done                                                                                     | c671a7c, next commit (one line per problem)                                                 |
| T4  | S5, S7 | inline | done                                                                                     | `npm run check` green; Dockerfile aligned to go 1.25 (tests pass with GOTOOLCHAIN=go1.25.0) |
| T5  | S8     | inline | done                                                                                     | ef09f23                                                                                     |
| T6  | S1–S8  | inline | partial: dev process still running (user must stop it); `check:race` and Windows not run | run `npm run dev` for real, stop it, `npm run check`                                        |

## Log

- L1 (2026-12-03, user): "Vamos a mejorar la dev experiencie de este proyecto, es algo tedioso de aterrizar en el, qué cosas se te ocurren ?"
- L2 (2026-12-03, user): "si hay gente q usan windows" (answer to: is anyone on Windows?). Consequence: no make or shell scripts; root package.json + Go orchestrator.
- L3 (2026-12-03) Friction seen in this session that drives the specs: 3 terminals and a 7-variable line to start; ports 8080/5180 busy; Vite refusing a second dev server; ECONNREFUSED when only Vite was started; multi-line paste with `\` breaking; configuration errors shown one at a time; go.mod `go 1.25` vs Dockerfile `golang:1.27`.

- L4 (2026-12-03) Risk: item 5 (Dockerfile Go version changed 1.27 -> 1.25, matches go.mod and CI). Race run and Windows run pending.

- L5 (2026-12-03) Correction: the first CI run of govulncheck found 14 stdlib vulnerabilities in Go 1.25.14, all fixed only in 1.26.x (1.25 is out of support). Aligning the Dockerfile down to 1.25 (L4) was wrong; go.mod, Dockerfile and docs now use 1.26 (govulncheck clean and tests green on go1.26.11). Risk: item 5.
